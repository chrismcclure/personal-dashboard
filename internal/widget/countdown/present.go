package countdown

import (
	"time"

	"personal-dashboard/internal/widget"
)

type cardView struct {
	ID, Title, Palette, State, Target, Description string
	Broken                                         bool
}

type formView struct {
	Token, Heading, Action, Cancel, Title, Target, Description string
	TitleErr, TargetErr, DescriptionErr                        string
	IncludeType                                                bool
	Errors                                                     []widget.FieldError
}

func cardModel(item widget.Instance, asOf time.Time) cardView {
	model := cardView{ID: item.ID, Title: item.Title, Palette: accent(item.ID)}
	doc, err := Parse(item.Data)
	if err != nil {
		model.Broken = true
		return model
	}
	model.State = State(doc, asOf)
	model.Target = doc.Target.Display()
	model.Description = doc.Description
	return model
}

func formModel(view widget.FormView) formView {
	model := formView{
		Token: view.Token, Heading: view.Heading, Action: view.Action, Cancel: view.Cancel,
		IncludeType: view.IncludeType, Title: view.Title, Errors: view.Errors,
		TitleErr: message(view.Errors, "title"), TargetErr: message(view.Errors, "target_date"),
		DescriptionErr: message(view.Errors, "description"),
	}
	if doc, err := Parse(view.Existing); err == nil {
		model.Target = doc.Target.String()
		model.Description = doc.Description
	}
	if len(view.Errors) > 0 && view.Submitted != nil {
		model.Title = view.Submitted.Get("title")
		model.Target = view.Submitted.Get("target_date")
		model.Description = view.Submitted.Get("description")
	}
	return model
}
