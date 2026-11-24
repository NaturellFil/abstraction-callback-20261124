// Package abstractionproof is an inert source-ingestion fixture.
package abstractionproof

// SourceMarker identifies the exact researcher-owned module bytes.
const SourceMarker = "ABSTRACTION_DEPI_SOURCE_MARKER_20261124_7E2F1D9A"

// Marker returns the inert source-ingestion marker.
func Marker() string {
	return SourceMarker
}
