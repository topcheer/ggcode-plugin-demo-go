module github.com/topcheer/ggcode-plugin-demo-go

go 1.23.0

require (
	github.com/google/uuid v1.6.0
	github.com/hashicorp/go-plugin v1.8.0
	github.com/topcheer/ggcode v0.0.0
	google.golang.org/grpc v1.81.1
)

// Before publishing, tag a version of ggcode and use it here.
// For local development, point this to your checkout:
// replace github.com/topcheer/ggcode => /path/to/ggcode
