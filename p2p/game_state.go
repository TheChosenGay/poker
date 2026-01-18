package p2p

type GameStatus uint8

const (
	GameStatusWaiting GameStatus = iota
	GameStatusDealing
	GameStatusPreFlop
	GameStatusFlop
	GameStatusTurn
	GameStatusRiver
	GameStatusEnd
)

func (s GameStatus) String() string {
	switch s {
	case GameStatusWaiting:
		return "Waiting"
	case GameStatusDealing:
		return "Dealing"
	case GameStatusPreFlop:
		return "PreFlop"
	case GameStatusFlop:
		return "Flop"
	case GameStatusTurn:
		return "Turn"
	case GameStatusRiver:
		return "River"
	case GameStatusEnd:
		return "End"
	default:
		return "Unknown"
	}
}

type GameState struct {
	Status   GameStatus
	IsDealer bool
}

func NewGameState(isDealer bool) GameState {
	return GameState{
		Status:   GameStatusWaiting,
		IsDealer: isDealer,
	}
}
