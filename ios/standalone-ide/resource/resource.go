package resource

type FindColor struct {
	X1, Y1, X2, Y2 int
	Colors         string
	Sim            float32
	Dir, DisplayID int
}
type CompareColor struct {
	Colors    string
	Sim       float32
	DisplayID int
}

func UseArchive(data []byte) bool                    { return false }
func Image(name string) *[]byte                      { return nil }
func Text(name string) (string, bool)                { return "", false }
func FindColors(name string) (FindColor, bool)       { return FindColor{}, false }
func CompareColors(name string) (CompareColor, bool) { return CompareColor{}, false }
