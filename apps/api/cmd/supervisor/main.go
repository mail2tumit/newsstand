// Command supervisor is the container entrypoint: it runs the API server
// and the worker as a pair under one PID 1.
//
// Either child exiting on its own terminates the other and fails the
// container visibly (exit 1) so the platform restarts the whole pair
// instead of leaving one dead job limping. SIGTERM/SIGINT from the
// platform is forwarded to both children; each already shuts down on its
// own terms (server 5s graceful, worker up to ~10s sequential job drain),
// and the supervisor SIGKILLs anything still alive after the grace period
// so shutdown stays bounded and no orphans survive the container.
package main

import (
	"log"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

// defaultGrace bounds how long the supervisor waits for the pair to stop
// after forwarding SIGTERM before SIGKILLing. The worker can take ~10s
// (two sequential 5s job drains), so the grace must exceed that.
const defaultGrace = 15 * time.Second

type child struct {
	name string
	cmd  *exec.Cmd
}

type childResult struct {
	name string
	err  error
}

func main() {
	serverBin := envOr("SERVER_BIN", "/usr/local/bin/server")
	workerBin := envOr("WORKER_BIN", "/usr/local/bin/worker")
	grace := defaultGrace
	if v := os.Getenv("SUPERVISOR_GRACE"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			grace = d
		} else {
			log.Printf("supervisor: ignoring invalid SUPERVISOR_GRACE=%q; using %s", v, grace)
		}
	}

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	os.Exit(run(serverBin, workerBin, grace, sigCh))
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// run starts both children and supervises them until a signal arrives or
// one child exits. It returns the process exit code: 0 for a signal-driven
// clean shutdown, 1 when a child failed to start or exited on its own.
func run(serverBin, workerBin string, grace time.Duration, sigCh <-chan os.Signal) int {
	results := make(chan childResult, 2)

	server, err := startChild("server", serverBin)
	if err != nil {
		log.Printf("supervisor: start server %q: %v", serverBin, err)
		return 1
	}
	pair := []*child{server}
	go watch(server, results)

	worker, err := startChild("worker", workerBin)
	if err != nil {
		log.Printf("supervisor: start worker %q: %v", workerBin, err)
		terminateAll(pair)
		waitAll(results, 1, pair, sigCh, grace)
		return 1
	}
	pair = append(pair, worker)
	go watch(worker, results)

	select {
	case sig := <-sigCh:
		log.Printf("supervisor: received %s; forwarding to server and worker", sig)
		terminateAll(pair)
		waitAll(results, 2, pair, sigCh, grace)
		return 0
	case r := <-results:
		log.Printf("supervisor: %s exited (%v); terminating the pair", r.name, r.err)
		terminateAll(pair)
		waitAll(results, 1, pair, sigCh, grace)
		return 1
	}
}

func startChild(name, bin string) (*child, error) {
	cmd := exec.Command(bin)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	log.Printf("supervisor: started %s pid=%d (%s)", name, cmd.Process.Pid, bin)
	return &child{name: name, cmd: cmd}, nil
}

func watch(c *child, results chan<- childResult) {
	results <- childResult{name: c.name, err: c.cmd.Wait()}
}

func terminateAll(pair []*child) {
	for _, c := range pair {
		if err := c.cmd.Process.Signal(syscall.SIGTERM); err != nil {
			log.Printf("supervisor: SIGTERM to %s: %v", c.name, err)
		}
	}
}

func killAll(pair []*child) {
	for _, c := range pair {
		if err := c.cmd.Process.Kill(); err != nil {
			log.Printf("supervisor: SIGKILL to %s: %v", c.name, err)
		}
	}
}

// waitAll reaps the remaining children, SIGKILLing after the grace period
// (or immediately on a second signal) so shutdown is always bounded.
func waitAll(results <-chan childResult, remaining int, pair []*child, sigCh <-chan os.Signal, grace time.Duration) {
	timer := time.NewTimer(grace)
	defer timer.Stop()
	killed := false
	for remaining > 0 {
		select {
		case r := <-results:
			log.Printf("supervisor: %s stopped (%v)", r.name, r.err)
			remaining--
		case sig := <-sigCh:
			if killed {
				continue
			}
			log.Printf("supervisor: received %s during shutdown; killing the pair", sig)
			killAll(pair)
			killed = true
			timer.Reset(5 * time.Second)
		case <-timer.C:
			if killed {
				log.Printf("supervisor: children did not exit after SIGKILL; giving up")
				return
			}
			log.Printf("supervisor: grace %s exceeded; killing the pair", grace)
			killAll(pair)
			killed = true
			timer.Reset(5 * time.Second)
		}
	}
}
