package bitwise

type cell struct {
	PosX int `json:"x"`
	PosY int `json:"y"`
}

type config struct {
	Patterns map[string][]cell `json:"patterns"`
}
