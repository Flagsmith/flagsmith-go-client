module github.com/Flagsmith/flagsmith-go-client/v5/sdk-spec

go 1.25.0

require github.com/Flagsmith/flagsmith-go-client/v5 v5.0.0

require (
	github.com/blang/semver/v4 v4.0.0 // indirect
	github.com/go-resty/resty/v2 v2.17.2 // indirect
	github.com/itlightning/dateparse v0.2.1 // indirect
	github.com/ohler55/ojg v1.28.10 // indirect
	golang.org/x/net v0.58.0 // indirect
)

// Build against the SDK source in this repository, not a published release.
// The required version above is a placeholder. When the SDK moves to a new major
// version, update the module path here and in the harness imports in the same change.
replace github.com/Flagsmith/flagsmith-go-client/v5 => ../
