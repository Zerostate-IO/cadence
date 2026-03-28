// Package contracts defines the internal service-to-service communication contracts.
//
// This package contains the HTTP/JSON request and response types used for
// internal communication between core-app and media-service. These contracts
// are intentionally separate from the external Subsonic API types to allow
// independent evolution of internal versus external interfaces.
//
// Key contract groups:
//   - StreamRequest/StreamResponse: media-service streaming operations
//   - CoverArtRequest/CoverArtResponse: cover art retrieval
//   - TranscodeRequest/TranscodeResponse: transcoding operations
//   - HealthRequest/HealthResponse: service health checks
package contracts
