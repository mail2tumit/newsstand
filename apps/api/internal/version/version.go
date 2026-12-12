// Package version holds the API release version, stamped at build time.
//
// The Docker build passes the release version through the APP_VERSION
// build arg into -ldflags -X (see the repo-root Dockerfile), falling back
// to the value compiled in here. Bump this together with the web version
// in apps/web/package.json for each user-visible release; the minor number
// signals a backward-compatible feature addition.
package version

// Version is the API release version (semantic versioning, pre-1.0).
var Version = "0.2.0"
