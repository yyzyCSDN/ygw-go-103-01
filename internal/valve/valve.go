package valve

import "fmt"

type State string

const (
	StateClosed State = "closed"
	StateOpen   State = "open"
	StateFault  State = "fault"
)

type Valve struct {
	ID        string
	Position  State
	Blocked   bool
	Confirmed bool
	Actions   int
}

func New(id string) *Valve {
	return &Valve{ID: id, Position: StateClosed}
}

func (v *Valve) Switch(target State) error {
	if v.Blocked {
		return &SwitchError{ID: v.ID, Position: v.Position}
	}
	if target != StateOpen && target != StateClosed {
		return fmt.Errorf("valve %s cannot switch to %q", v.ID, target)
	}
	v.Position = target
	v.Confirmed = false
	v.Actions++
	return nil
}

func (v *Valve) Confirm() error {
	if v.Position == StateClosed {
		return fmt.Errorf("valve %s is closed, nothing to confirm", v.ID)
	}
	v.Confirmed = true
	return nil
}

func (v *Valve) Snapshot() Snapshot {
	return Snapshot{
		ID:        v.ID,
		Position:  v.Position,
		Confirmed: v.Confirmed,
		Actions:   v.Actions,
	}
}
