package train

import "testing"

func TestDueThresholds(t *testing.T) {
	if Due(299, 400, State{}) {
		t.Fatal("expected first train to wait for 300 captures")
	}
	if !Due(300, 300, State{}) {
		t.Fatal("expected first train at 300 captures")
	}
	state := State{TrainedCaptures: 300, TrainedTasks: 310}
	if Due(320, 459, state) {
		t.Fatal("expected retrain to wait for 150 new tasks")
	}
	if !Due(320, 460, state) {
		t.Fatal("expected retrain after 150 new tasks")
	}
}
