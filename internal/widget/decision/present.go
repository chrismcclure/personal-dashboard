package decision

import (
	"time"

	"personal-dashboard/internal/widget"
)

type cardView struct {
	ID, Title, Palette, Status, Review, Preview, Commitment, Criteria, Start, Outcome, Notes, ReviewedAt string
	Broken, Due, Reviewed                                                                                bool
}

type formView struct {
	Token, Heading, Action, Cancel, Title, Commitment, Criteria, Start, Review string
	TitleErr, CommitmentErr, CriteriaErr, StartErr, ReviewErr                  string
	IncludeType                                                                bool
	Errors                                                                     []widget.FieldError
	Locked                                                                     bool
}

func cardModel(item widget.Instance, asOf time.Time) cardView {
	model := cardView{ID: item.ID, Title: item.Title, Palette: accent(item.ID)}
	doc, err := Parse(item.Data)
	if err != nil {
		model.Broken = true
		return model
	}
	model.Status = Status(doc, asOf)
	model.Review = doc.Review.Display()
	model.Start = doc.Start.Display()
	model.Commitment = doc.Commitment
	model.Criteria = doc.Criteria
	model.Preview = Preview(doc.Commitment)
	model.Due = Due(doc, asOf)
	if doc.Decision != nil {
		model.Reviewed = true
		model.Outcome = OutcomeLabel(doc.Decision.Outcome)
		model.Notes = doc.Decision.Notes
		model.ReviewedAt = stamp(doc.Decision.At)
	}
	return model
}

func formModel(view widget.FormView) formView {
	model := formView{
		Token: view.Token, Heading: view.Heading, Action: view.Action, Cancel: view.Cancel,
		IncludeType: view.IncludeType, Title: view.Title, Errors: view.Errors,
		TitleErr: message(view.Errors, "title"), CommitmentErr: message(view.Errors, "commitment"),
		CriteriaErr: message(view.Errors, "criteria"), StartErr: message(view.Errors, "start_date"),
		ReviewErr: message(view.Errors, "review_date"),
	}
	if doc, err := Parse(view.Existing); err == nil {
		model.Commitment = doc.Commitment
		model.Criteria = doc.Criteria
		model.Start = doc.Start.String()
		model.Review = doc.Review.String()
		model.Locked = doc.Decision != nil
	}
	if len(view.Errors) > 0 && view.Submitted != nil {
		model.Title = view.Submitted.Get("title")
		model.Commitment = view.Submitted.Get("commitment")
		model.Criteria = view.Submitted.Get("criteria")
		model.Start = view.Submitted.Get("start_date")
		model.Review = view.Submitted.Get("review_date")
	}
	return model
}
