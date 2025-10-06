package main

type Details struct {
	ApiVersion string `json:"apiversion"`
	Author     string `json:"author,omitempty"`
	Color      string `json:"color,omitempty"`
	Head       string `json:"head,omitempty"`
	Tail       string `json:"tail,omitempty"`
	Version    string `json:"version,omitempty"`
}
type Source string

const (
	SourceTournament Source = "tournament"
	SourceLeague     Source = "league"
	SourceArena      Source = "arena"
	SourceChallenge  Source = "challenge"
	SourceCustom     Source = "custom"
)

type Ruleset struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}
type Game struct {
	Id      string  `json:"id"`
	Ruleset Ruleset `json:"ruleset"`
	Map     string  `json:"map"`
	Timeout int     `json:"timeout"`
	Source  Source  `json:"string"`
}
type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}
type Board struct {
	Height  int        `json:"height"`
	Width   int        `json:"width"`
	Food    []Position `json:"food"`
	Hazards []Position `json:"hazards"`
	Snakes  []Snake    `json:"snakes"`
}
type Snake struct {
	Id      string     `json:"id"`
	Name    string     `json:"name"`
	Health  int        `json:"health"`
	Body    []Position `json:"body"`
	Latency string     `json:"latency"`
	Head    Position   `json:"head"`
	Length  int        `json:"length"`
	Shout   string     `json:"shout"`
	Squad   string     `json:"squad"`
}

type Move string

const (
	MoveUp    Move = "up"
	MoveDown  Move = "down"
	MoveLeft  Move = "left"
	MoveRight Move = "right"
)

type MoveRequest struct {
	Game  Game  `json:"game"`
	Turn  int   `json:"turn"`
	Board Board `json:"board"`
	You   Snake `json:"you"`
}

type MoveResponse struct {
	Move  Move   `json:"move"`
	Shout string `json:"shout,omitempty"`
}
