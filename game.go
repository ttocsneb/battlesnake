package main

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/sirupsen/logrus"
)

const UINTMAX uint = ^uint(0)
const UINTMIN uint = 0
const INTMAX int = int(UINTMAX >> 1)
const INTMIN int = -INTMAX - 1

func (self *Position) Up() Position {
	return Position{
		X: self.X,
		Y: self.Y + 1,
	}
}
func (self *Position) Down() Position {
	return Position{
		X: self.X,
		Y: self.Y - 1,
	}
}
func (self *Position) Left() Position {
	return Position{
		X: self.X - 1,
		Y: self.Y,
	}
}
func (self *Position) Right() Position {
	return Position{
		X: self.X + 1,
		Y: self.Y,
	}
}

func (self *Position) Dist(pos Position) int {
	x := pos.X - self.X
	y := pos.Y - self.Y
	if x < 0 {
		x = -x
	}
	if y < 0 {
		y = -y
	}
	return x + y
}

func (self *Board) NearestFood(pos Position) (Position, bool) {
	var closest Position
	dist := INTMAX
	found := false
	for _, food := range self.Food {
		d := food.Dist(pos)
		if d < dist {
			found = true
			closest = food
			dist = d
		}
	}
	return closest, found
}

func (self *Board) InDanger(pos ...Position) bool {
	for _, danger := range self.Hazards {
		for _, p := range pos {
			if p == danger {
				return true
			}
		}
	}
	return false
}

func (self *Board) Walls() []Position {
	walls := []Position{}
	for _, snek := range self.Snakes {
		walls = append(walls, snek.Body...)
	}
	return walls
}

func reachedDeadline(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return true
	default:
		return false
	}
}

func deadlineErr(ctx context.Context) error {
	if reachedDeadline(ctx) {
		return ctx.Err()
	}
	return nil
}

type moveOption struct {
	dir   Move
	pos   Position
	score int
}

func NextMove(game MoveRequest) []moveOption {
	me := game.You
	walls := game.Board.Walls()

	is_valid := func(pos Position) bool {
		if pos.X < 0 || pos.Y < 0 {
			return false
		}
		if pos.X >= game.Board.Width || pos.Y >= game.Board.Height {
			return false
		}
		if slices.Contains(walls, pos) {
			return false
		}
		return true
	}

	type move struct {
		score int
		pos   Position
		logs  []string
	}

	possible_collisions := map[Position][]Snake{}
	append_collision := func(snake Snake, pos Position) {
		items := []Snake{}
		if list, exists := possible_collisions[pos]; exists {
			items = list
		}
		if !slices.ContainsFunc(items, func(item Snake) bool { return item.Id == snake.Id }) {
			possible_collisions[pos] = append(items, snake)
		}
	}
	for _, snek := range game.Board.Snakes {
		if snek.Head == me.Head {
			continue
		}
		if pos := snek.Head.Left(); is_valid(pos) {
			append_collision(snek, pos)
		}
		if pos := snek.Head.Up(); is_valid(pos) {
			append_collision(snek, pos)
		}
		if pos := snek.Head.Right(); is_valid(pos) {
			append_collision(snek, pos)
		}
		if pos := snek.Head.Down(); is_valid(pos) {
			append_collision(snek, pos)
		}
	}
	starting_score := func(m *move) bool {
		pos := m.pos
		score := 0
		if slices.Contains(game.Board.Hazards, pos) {
			score = -100
		}

		would_die := false
		would_win := false
		if snakes, exists := possible_collisions[pos]; exists {
			for _, snake := range snakes {
				if snake.Length >= me.Length {
					would_die = true
				}
				if me.Length > snake.Length {
					would_win = true
				}
			}
		}
		if would_die {
			score -= 1000
			// return false
		}
		if would_win {
			score += 100
		}
		m.score = score
		return true
	}

	moves := make(map[Move]*move)
	if pos := me.Head.Left(); is_valid(pos) {
		m := &move{pos: pos}
		if starting_score(m) {
			moves[MoveLeft] = m
		}
	}
	if pos := me.Head.Up(); is_valid(pos) {
		m := &move{pos: pos}
		starting_score(m)
		if starting_score(m) {
			moves[MoveUp] = m
		}
	}
	if pos := me.Head.Down(); is_valid(pos) {
		m := &move{pos: pos}
		starting_score(m)
		if starting_score(m) {
			moves[MoveDown] = m
		}
	}
	if pos := me.Head.Right(); is_valid(pos) {
		m := &move{pos: pos}
		starting_score(m)
		if starting_score(m) {
			moves[MoveRight] = m
		}
	}

	if len(moves) == 0 {
		return []moveOption{}
	}
	for _, pos := range game.Board.Food {
		var shortest *move = nil
		dist := INTMAX
		for _, move := range moves {
			if d := move.pos.Dist(pos); d < dist {
				shortest = move
				dist = d
			}
		}
		if shortest != nil {
			total := float64(game.Board.Height + game.Board.Width)
			k := (total - float64(dist)) / total
			score := int(k * k * total)
			if slices.Contains(game.Board.Hazards, pos) {
				score /= 2
			}
			shortest.score += score
		}
	}

	mvs := make([]moveOption, 0, len(moves))
	for dir, move := range moves {
		mvs = append(mvs, moveOption{
			dir:   dir,
			pos:   move.pos,
			score: move.score,
		})
	}
	// logrus.Debug(mvs)
	return mvs

	// var bests []Move = []Move{MoveUp}
	// score := INTMIN
	// scores := []string{}
	// for dir, move := range moves {
	// 	scores = append(scores, fmt.Sprintf("%s: %d", dir, move.score))
	// 	if move.score > score {
	// 		bests = []Move{dir}
	// 		score = move.score
	// 	} else if move.score == score {
	// 		bests = append(bests, dir)
	// 	}
	// }
	// logrus.Infof("[%s] [%d] Scores: %s", game.Game.Id, game.Turn, strings.Join(scores, ", "))

	// for _, best := range bests {
	// 	for _, log := range moves[best].logs {
	// 		logrus.Infof("[%s] [%d] %s", game.Game.Id, game.Turn, log)
	// 	}
	// }

	// i := 0
	// if len(bests) > 1 {
	// 	n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(bests))))
	// 	i = int(n.Int64())
	// }

	// return MoveResponse{
	// 	Move: bests[i],
	// }, moves[bests[i]].score
}

func CalculateMove(ctx context.Context, game MoveRequest) (MoveResponse, error) {
	type move struct {
		dir   Move
		score int
		game  MoveRequest
	}

	moves := []move{}

	add_moves := func(game MoveRequest, originalMove Move, originalScore int) {
		for _, opt := range NextMove(game) {
			mv := originalMove
			newScore := originalScore + opt.score - 10
			newMe := Snake(game.You)
			newMe.Head = opt.pos
			newMe.Body = append([]Position{opt.pos}, newMe.Body[:len(newMe.Body)-1]...)

			if game.Board.InDanger(newMe.Head) {
				newMe.Health -= 20
			} else {
				newMe.Health -= 1
			}
			if newMe.Health <= 0 {
				continue
			}

			meIndex := slices.IndexFunc(game.Board.Snakes, func(snek Snake) bool {
				return snek.Head == game.You.Head
			})
			newSnakes := game.Board.Snakes
			if meIndex != -1 {
				newSnakes = append(append(newSnakes[:meIndex], newMe), newSnakes[meIndex+1:]...)
			}

			newFood := game.Board.Food
			if i := slices.Index(newFood, opt.pos); i != -1 {
				// logrus.Debugf("Collected food when going %s", opt.dir)
				newScore += 1000
				newMe.Health = 100
				newFood = append(game.Board.Food[:i], game.Board.Food[i+1:]...)
			}

			newGame := MoveRequest{
				Game: game.Game,
				Turn: game.Turn + 1,
				Board: Board{
					Height:  game.Board.Height,
					Width:   game.Board.Width,
					Food:    newFood,
					Hazards: game.Board.Hazards,
					Snakes:  newSnakes,
				},
				You: newMe,
			}
			if mv == "" {
				mv = opt.dir
			}

			insertLoc := len(moves)
			for i, mov := range moves {
				if mov.score < newScore {
					insertLoc = i
					break
				}
			}

			newMove := move{
				dir:   mv,
				score: newScore,
				game:  newGame,
			}
			if insertLoc == 0 {
				if len(moves) > 0 {
					// logrus.Infof("Inserting %d before %d", newScore, moves[0].score)
				}
				moves = append([]move{newMove}, moves...)
			} else if insertLoc == len(moves) {
				// logrus.Infof("Inserting %d after %d", newScore, moves[len(moves)-1].score)
				moves = append(moves, newMove)
			} else {
				// logrus.Infof("Inserting %d between %d and %d", newScore, moves[insertLoc-1].score, moves[insertLoc].score)
				moves = append(append(moves[:insertLoc], newMove), moves[insertLoc:]...)
			}

		}
	}

	add_moves(game, "", 0)
	originals := []move(moves)

	// for _, m := range moves {
	// 	logrus.Debug("Starting Move: ", m.dir, " ", m.score)
	// }

	// for i := 0; i < 1000 && len(moves) > 0; i++ {
	// 	next := moves[0]
	// 	moves = moves[1:]
	// 	add_moves(next.game, next.dir, next.score)
	// 	if len(moves) > 100 {
	// 		moves = moves[:100]
	// 	}
	// 	if reachedDeadline(ctx) {
	// 		break
	// 	}
	// }

	for i := 0; i < 10; i++ {
		newMoves := moves
		if len(newMoves) > 100 {
			newMoves = newMoves[:100]
		}
		moves = []move{}
		for _, next := range newMoves {
			// next := moves[0]
			// moves = moves[1:]
			add_moves(next.game, next.dir, next.score)
			if reachedDeadline(ctx) {
				break
			}
		}
	}
	if len(moves) == 0 {
		moves = originals
	}

	if len(moves) == 0 {
		logrus.Error("No More Moves!")
		return MoveResponse{
			Move:  MoveUp,
			Shout: "No More Moves!",
		}, ctx.Err()
	}
	tally := make(map[Move]int)
	for _, move := range moves {
		val, exists := tally[move.dir]
		if !exists {
			val = 0
		}
		tally[move.dir] = val + 1
	}

	out := []string{}
	for key, count := range tally {
		out = append(out, fmt.Sprintf("%s=%d", key, count))
	}
	logrus.Infof("[%d] Calculated %d moves into the future with a score of %d (%d possible) (%v)",
		game.Turn, moves[0].game.Turn-game.Turn, moves[0].score, len(moves), strings.Join(out, ", "))
	return MoveResponse{
		Move: moves[0].dir,
	}, ctx.Err()
}
