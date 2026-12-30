package statemachine

import (
	"fmt"
	"time"
)

const (
	INIT    = 0
	RUNNING = 1
	STOPPED = 2
)

type S_TransEvent struct {
	cmd       string
	nextState Stater
}

type StateMachine struct {
	State
	finalState   Stater
	machineState int
	transCh      chan S_TransEvent
}

func NewStateMachine() *StateMachine {
	return &StateMachine{
		State:   NewState(),
		transCh: make(chan S_TransEvent, 128),
	}
}

func (s *StateMachine) AddFinalState(finalState Stater) {
	s.finalState = finalState
}

func (s *StateMachine) setTransEvent(transEvent S_TransEvent) {
	select {
	case s.transCh <- transEvent:
	default:
		fmt.Println("trans event channel full, drop event")
	}
}

func (s *StateMachine) executeState() {
	if s.currentState == nil {
		fmt.Println("null point currentState!")
		time.Sleep(time.Duration(1) * time.Second)
		return
	}

	if s.currentState != s.lastState {
		if s.lastState != nil {
			if s.lastState == s.finalState {
				s.lastState.OnExit()
			} else {
				s.lastState.StateExit()
			}
		}
		s.lastState = s.currentState
	}

	s.currentState.ExecuteState()
}

func (s *StateMachine) TransferState(transState string) {
	value, ok := s.StateMap[transState]

	if ok {
		transEvent := S_TransEvent{"transfer", value}
		s.setTransEvent(transEvent)
	} else {
		transEvent := S_TransEvent{"transfer", nil}
		s.setTransEvent(transEvent)
	}
}

func (s *StateMachine) executeFinalState() {
	if s.finalState != nil {
		s.finalState.OnEntry("")
		s.lastState = s.finalState
	}
}

func (s StateMachine) getMachineState() int {
	return s.machineState
}

func (s *StateMachine) setMachineState(state int) {
	s.machineState = state
}

func (s *StateMachine) transferOperate() {
	var transEvent S_TransEvent

	select {
	case transEvent = <-s.transCh:
	default:
		return
	}

	if transEvent.cmd == "start" {
		if RUNNING == s.getMachineState() {
			return
		}
		s.autoSetInitState()
		s.currentState = s.initState
		if s.currentState != nil {
			s.currentState.StateEntry()
		}

		s.setMachineState(RUNNING)
	} else if transEvent.cmd == "stop" {
		if STOPPED == s.getMachineState() {
			return
		}

		if s.lastState != nil {
			s.lastState.StateExit()
		}

		s.lastState = nil
		s.executeFinalState()
		s.setMachineState(STOPPED)
	} else {
		if STOPPED == s.getMachineState() {
			fmt.Println("state machine stopped, ignore transfer")
			return
		}

		if transEvent.nextState == s.currentState {
			return
		}

		s.lastState = s.currentState
		s.currentState = transEvent.nextState
		if s.currentState != nil {
			s.currentState.StateEntry()
		}
	}
}

func (s *StateMachine) RunningMachine() {
	for {
		time.Sleep(time.Duration(10) * time.Microsecond)
		s.transferOperate()

		switch s.machineState {
		case RUNNING:
			s.executeState()
		case STOPPED:
			time.Sleep(time.Duration(10) * time.Microsecond)
		}
	}
}

func (s *StateMachine) Start() {
	transEvent := S_TransEvent{"start", nil}
	s.setTransEvent(transEvent)
}

func (s *StateMachine) Stop() {
	transEvent := S_TransEvent{"stop", nil}
	s.setTransEvent(transEvent)
}

func (s *StateMachine) autoSetInitState() {
	if s.initState == nil && len(s.StateMap) == 1 {
		for _, v := range s.StateMap {
			s.initState = v
			break
		}
	}
}
