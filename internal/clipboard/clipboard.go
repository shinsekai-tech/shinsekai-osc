package clipboard

// Clipboard receives decoded terminal clipboard requests.
// selection is "c" for CLIPBOARD or "p" for PRIMARY.
type Clipboard interface {
	Set(selection string, data []byte) error
}
