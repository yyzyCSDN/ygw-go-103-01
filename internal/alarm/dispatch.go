package alarm

import (
	"pharmacipsip/internal/event"
)

type Dispatcher struct {
	Manager *Manager
	Bus     *event.Bus
}

func NewDispatcher(manager *Manager, bus *event.Bus) *Dispatcher {
	return &Dispatcher{Manager: manager, Bus: bus}
}

func (d *Dispatcher) Dispatch(unit string, code int, message string) {
	severity := d.Manager.Evaluate(unit, code, message)
	entry := d.Manager.Raise("alarm-"+unit+"-"+message, unit, severity, message)
	d.Manager.Escalate(entry.ID)
	d.Bus.Publish(event.TypeAlarmRaised, event.Event{
		Type:    event.TypeAlarmRaised,
		Unit:    unit,
		Message: message,
		Code:    code,
	})
}
