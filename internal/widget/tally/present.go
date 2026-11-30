package tally

import (
	"strconv"
	"time"

	"personal-dashboard/internal/widget"
)

type cardView struct {
	ID, Title, Palette, Count, Unit, GoalText, ProgressText, AdjustErr string
	Broken, HasGoal                                                    bool
	Progress                                                           int
	Rows                                                               []rowView
}

type rowView struct {
	Delta, Note, At string
}

type formView struct {
	Token, Heading, Action, Cancel, Title, Unit, Initial, Goal string
	TitleErr, UnitErr, InitialErr, GoalErr                     string
	IncludeType, HasHistory                                    bool
	Errors                                                     []widget.FieldError
}

func cardModel(item widget.Instance, asOf time.Time, errs []widget.FieldError) cardView {
	model := cardView{ID: item.ID, Title: item.Title, Palette: accent(item.ID), AdjustErr: message(errs, "adjustment")}
	doc, err := Parse(item.Data)
	if err != nil {
		model.Broken = true
		return model
	}
	total := Total(doc)
	model.Count = strconv.Itoa(total)
	model.Unit = doc.Unit
	if pct, ok := Progress(total, doc.Goal); ok {
		model.HasGoal = true
		model.Progress = pct
		model.GoalText = strconv.Itoa(total) + " of " + strconv.Itoa(*doc.Goal)
		model.ProgressText = strconv.Itoa(pct) + "% of goal"
	}
	for i := len(doc.Entries) - 1; i >= 0; i-- {
		entry := doc.Entries[i]
		sign := strconv.Itoa(entry.Delta)
		if entry.Delta > 0 {
			sign = "+" + sign
		}
		model.Rows = append(model.Rows, rowView{Delta: sign, Note: entry.Note, At: stamp(entry.At)})
	}
	_ = asOf
	return model
}

func formModel(view widget.FormView) formView {
	model := formView{
		Token: view.Token, Heading: view.Heading, Action: view.Action, Cancel: view.Cancel,
		IncludeType: view.IncludeType, Title: view.Title, Initial: "0", Errors: view.Errors,
		TitleErr: message(view.Errors, "title"), UnitErr: message(view.Errors, "unit"),
		InitialErr: message(view.Errors, "initial"), GoalErr: message(view.Errors, "goal"),
	}
	if doc, err := Parse(view.Existing); err == nil {
		model.HasHistory = true
		model.Unit = doc.Unit
		if doc.Goal != nil {
			model.Goal = strconv.Itoa(*doc.Goal)
		}
	}
	if len(view.Errors) > 0 && view.Submitted != nil {
		model.Title = view.Submitted.Get("title")
		model.Unit = view.Submitted.Get("unit")
		model.Initial = view.Submitted.Get("initial")
		model.Goal = view.Submitted.Get("goal")
	}
	return model
}
