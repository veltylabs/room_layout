package tests

import (
	"testing"

	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/time"
)

type stubHours struct {
	byWeekday map[int]time.DayLimits
}

func (s stubHours) DayLimits(date time.Unix) (time.DayLimits, error) {
	wd := int(time.WeekdayUTC(date))
	if lim, ok := s.byWeekday[wd]; ok {
		return lim, nil
	}
	return time.DayLimits{Open: false}, nil
}

func TestDayBlocks_DefaultAndClinicHours(t *testing.T) {
	zone, _ := time.LoadZone("America/Santiago")
	now := time.NowNano()

	ms, me, as, ae, open, err := roomlayout.DayBlocks(nil, zone, now, 1)
	if err != nil || !open || ms != 9*60 || me != 13*60 || as != 14*60 || ae != 18*60 {
		t.Fatalf("default blocks mismatch: %d-%d, %d-%d, open=%v, err=%v", ms, me, as, ae, open, err)
	}

	h := stubHours{byWeekday: map[int]time.DayLimits{
		1: {Open: true, OpenMin: 8*60 + 30, CloseMin: 19*60 + 30},
		6: {Open: false},
	}}
	ms, me, as, ae, open, err = roomlayout.DayBlocks(h, zone, now, 1)
	if err != nil || !open || ms != 8*60+30 || me != 13*60 || as != 14*60 || ae != 19*60+30 {
		t.Fatalf("monday clinic blocks mismatch: %d-%d, %d-%d, open=%v, err=%v", ms, me, as, ae, open, err)
	}
	_, _, _, _, open, err = roomlayout.DayBlocks(h, zone, now, 6)
	if err != nil || open {
		t.Fatalf("saturday should be closed: open=%v, err=%v", open, err)
	}

	env := newTestEnv("tenantA")
	var list roomlayout.DayBlockOptionList
	if err := call("u1", nil, env.mod, "day_block_option", model.Read, &crud.ReadArgs{Limit: crud.MaxPage, Filter: &roomlayout.DayBlockOption{}}, &list); err != nil {
		t.Fatalf("day_block_option read failed: %v", err)
	}
	if len(list) != 6 {
		t.Fatalf("expected 6 days (Mon..Sat), got %d", len(list))
	}
}
