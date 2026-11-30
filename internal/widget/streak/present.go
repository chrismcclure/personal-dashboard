package streak

import (
	"time"

	"personal-dashboard/internal/widget"
)

type cardView struct {
	ID          string
	Title       string
	Palette     string
	Broken      bool
	Current     string
	Started     string
	Best        string
	Description string
	Runs        []runView
}

type runView struct {
	Days  string
	Start string
	End   string
	Note  string
}

type formView struct {
	Token          string
	Heading        string
	Action         string
	Cancel         string
	IncludeType    bool
	Title          string
	Start          string
	Description    string
	TitleErr       string
	StartErr       string
	DescriptionErr string
	Errors         []widget.FieldError
}

func cardModel(item widget.Instance, asOf time.Time) cardView {
	model := cardView{ID: item.ID, Title: item.Title, Palette: accent(item.ID)}
	doc, err := Parse(item.Data)
	if err != nil {
		model.Broken = true
		return model
	}
	model.Description = doc.Description
	model.Started = doc.CurrentStart.Display()
	if days, ok := CurrentDays(doc, asOf); ok {
		model.Current = DayLabel(days)
	} else {
		model.Current = "Start date is in the future"
	}
	model.Best = DayLabel(Longest(doc, asOf))
	for _, run := range doc.Runs {
		model.Runs = append(model.Runs, runView{
			Days: DayLabel(ArchivedDays(run)), Start: run.Start.Display(), End: run.End.Display(), Note: run.Note,
		})
	}
	return model
}

func formModel(view widget.FormView) formView {
	model := formView{
		Token: view.Token, Heading: view.Heading, Action: view.Action, Cancel: view.Cancel,
		IncludeType: view.IncludeType, Title: view.Title, Errors: view.Errors,
		TitleErr: message(view.Errors, "title"), StartErr: message(view.Errors, "start_date"),
		DescriptionErr: message(view.Errors, "description"),
	}
	if doc, err := Parse(view.Existing); err == nil {
		model.Start = doc.CurrentStart.String()
		model.Description = doc.Description
	}
	if len(view.Errors) > 0 && view.Submitted != nil {
		model.Title = view.Submitted.Get("title")
		model.Start = view.Submitted.Get("start_date")
		model.Description = view.Submitted.Get("description")
	}
	return model
}

func invalid(err string) string {
	if err != "" {
		return "true"
	}
	return "false"
}
