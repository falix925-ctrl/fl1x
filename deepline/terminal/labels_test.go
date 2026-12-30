package terminal

import (
	"strings"
	"testing"

	"deepline/equipment"
)

// Quest rewards are listed by name, not by internal item ID.
func TestQuestRewardsShowItemNames(t *testing.T) {
	m := hubModel(t)
	checked := 0
	for i := range m.content.Quests.Quests {
		q := &m.content.Quests.Quests[i]
		if len(q.Reward.Items) == 0 {
			continue
		}
		clear(m.g.Quests.States)
		m.g.Quests.Start(q, 1)
		m.scr = scrLog
		m.cursors[scrLog] = 0
		for j, e := range m.questEntries() {
			if e.q.ID == q.ID {
				m.cursors[scrLog] = j
			}
		}
		view := m.viewQuests(200, 40)
		for _, it := range q.Reward.Items {
			if name := m.itemName(equipment.Slot(it.Slot), it.ID); !strings.Contains(view, "× "+name) {
				t.Errorf("%s: reward %q isn't shown by name", q.ID, name)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no quest gives items")
	}
}

// Every boat for sale says which water its tier opens up.
func TestEveryBoatTierHasNote(t *testing.T) {
	for _, b := range hubModel(t).content.Equipment.Boats {
		if tierNotes[b.Tier] == "" {
			t.Errorf("%s: no note for tier %d", b.Name, b.Tier)
		}
	}
}
