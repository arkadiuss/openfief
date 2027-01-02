package connectapi

import (
	"context"
	"strconv"
	"time"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/views"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// GetFiefWakeSettings returns what wakes a fief's agent.
func (s *fiefChangeService) GetFiefWakeSettings(ctx context.Context, req *connect.Request[viewsv1.GetFiefWakeSettingsRequest]) (*connect.Response[viewsv1.GetFiefWakeSettingsResponse], error) {
	got, err := s.changes.WakeSettings(ctx, changerOf(req.Msg), req.Msg.GetFiefId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	move := &viewsv1.FiefPriceMove{Move: &viewsv1.FiefPriceMove_None{None: true}}
	if p := got.PriceMovePercent; p != nil {
		move.Move = &viewsv1.FiefPriceMove_Percent{Percent: p.String()}
	}
	return connect.NewResponse(&viewsv1.GetFiefWakeSettingsResponse{
		Schedule: pbSchedule(got.Schedule), ScheduleSet: got.OwnerSet, DefaultSchedule: pbSchedule(got.Default),
		EventWakesADay: count(got.EventWakes), DefaultEventWakesADay: count(got.DefaultEventWakes),
		PriceMove: move, SuggestedPriceMovePercent: strconv.Itoa(got.SuggestedPriceMovePercent),
	}), nil
}

// SetFiefWakeSettings sets what wakes a fief's agent.
func (s *fiefChangeService) SetFiefWakeSettings(ctx context.Context, req *connect.Request[viewsv1.SetFiefWakeSettingsRequest]) (*connect.Response[viewsv1.SetFiefWakeSettingsResponse], error) {
	on, err := wakeChangeOf(req.Msg)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	if err := s.changes.SetWakeSettings(ctx, changerOf(req.Msg), req.Msg.GetFiefId(), on); err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&viewsv1.SetFiefWakeSettingsResponse{}), nil
}

// wakeChangeOf returns what m sets. What the values may be is orchestration's to check.
func wakeChangeOf(m *viewsv1.SetFiefWakeSettingsRequest) (*views.FiefWakeChange, error) {
	out := &views.FiefWakeChange{}
	if m.GetSchedule() != nil {
		schedule, err := scheduleOf(m.GetSchedule())
		if err != nil {
			return nil, err
		}
		out.Schedule = schedule
	}
	if m.EventWakesADay != nil {
		n := int(m.GetEventWakesADay())
		out.EventWakes = &n
	}
	if m.GetPriceMove() == nil {
		return out, nil
	}
	switch move := m.GetPriceMove().GetMove().(type) {
	case *viewsv1.FiefPriceMove_Percent:
		percent, err := decimalOf("price_move.percent", move.Percent)
		if err != nil {
			return nil, err
		}
		out.PriceMove = &views.FiefPriceMove{Percent: &percent}
	case *viewsv1.FiefPriceMove_None:
		if !move.None {
			return nil, noValue("price_move.none", nil)
		}
		out.PriceMove = &views.FiefPriceMove{}
	default:
		return nil, noValue("price_move", nil)
	}
	return out, nil
}

func scheduleOf(m *viewsv1.FiefWakeSchedule) (*views.FiefWakeSchedule, error) {
	cadence, err := wordOf("schedule.cadence", viewsv1.FiefWakeCadence_name, "FIEF_WAKE_CADENCE_", int32(m.GetCadence()))
	if err != nil {
		return nil, err
	}
	out := &views.FiefWakeSchedule{Cadence: cadence}
	if m.GetCadence() != viewsv1.FiefWakeCadence_FIEF_WAKE_CADENCE_WEEKLY {
		return out, nil
	}
	day := m.GetWeekday()
	if _, ok := viewsv1.FiefWeekday_name[int32(day)]; !ok || day == viewsv1.FiefWeekday_FIEF_WEEKDAY_UNSPECIFIED {
		return nil, noValue("schedule.weekday", nil)
	}
	// The contract counts from Monday, 1, and Go from Sunday, 0.
	out.Weekday = time.Weekday(day % 7) //nolint:mnd // the days of a week
	return out, nil
}

func pbSchedule(s views.FiefWakeSchedule) *viewsv1.FiefWakeSchedule {
	out := &viewsv1.FiefWakeSchedule{Cadence: fiefWord[viewsv1.FiefWakeCadence](viewsv1.FiefWakeCadence_value, "FIEF_WAKE_CADENCE_", s.Cadence)}
	if out.GetCadence() == viewsv1.FiefWakeCadence_FIEF_WAKE_CADENCE_WEEKLY {
		out.Weekday = viewsv1.FiefWeekday((int(s.Weekday)+6)%7 + 1) //nolint:mnd // 1 to 7, from Monday
	}
	return out
}
