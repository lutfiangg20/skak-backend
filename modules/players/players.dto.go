package players

type Player struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	Play int    `json:"play"`
	Win  int    `json:"win"`
	Draw int    `json:"draw"`
	Lose int    `json:"lose"`
}
