package burndown

import (
	"bytes"
	"encoding/json"
	"errors"
)

const (
	TypeID   = "burndown"
	typeName = "Burndown"
	typeDesc = "Track a remaining amount and estimate when it reaches a target."

	CadenceWeekly   = "weekly"
	CadenceBiweekly = "biweekly"
	CadenceMonthly  = "monthly"
)

// Document is the validated Burndown configuration and recorded events.
type Document struct {
	Unit         string
	Scale        int
	StartAmount  int64
	StartDate    Date
	TargetAmount int64
	Schedules    []Schedule
	Actuals      []Actual
	Observations []Observation
}

// Schedule is one recurring forecast reduction.
type Schedule struct {
	ID        string
	Amount    int64
	Cadence   string
	FirstDate Date
}

// Actual is one recorded reduction. A schedule link is set only when the user confirmed that occurrence.
type Actual struct {
	ID             string
	Date           Date
	Amount         int64
	ScheduleID     string
	OccurrenceDate Date
}

// Observation is a recorded remaining balance at the end of a date.
type Observation struct {
	ID     string
	Date   Date
	Amount int64
}

type documentFile struct {
	Unit         string            `json:"unit"`
	Scale        int               `json:"scale"`
	StartAmount  string            `json:"start_amount"`
	StartDate    string            `json:"start_date"`
	TargetAmount string            `json:"target_amount"`
	Schedules    []scheduleFile    `json:"schedules"`
	Actuals      []actualFile      `json:"actuals"`
	Observations []observationFile `json:"observations"`
}

type scheduleFile struct {
	ID        string `json:"id"`
	Amount    string `json:"amount"`
	Cadence   string `json:"cadence"`
	FirstDate string `json:"first_date"`
}

type actualFile struct {
	ID             string `json:"id"`
	Date           string `json:"date"`
	Amount         string `json:"amount"`
	ScheduleID     string `json:"schedule_id,omitempty"`
	OccurrenceDate string `json:"occurrence_date,omitempty"`
}

type observationFile struct {
	ID     string `json:"id"`
	Date   string `json:"date"`
	Amount string `json:"amount"`
}

// Parse decodes a Burndown document and rejects unknown fields.
// Implements: BD-002, DATA-005
// Spec: docs/specs/0002-burndown.md
func Parse(data []byte) (Document, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var file documentFile
	if err := decoder.Decode(&file); err != nil {
		return Document{}, err
	}
	if decoder.More() {
		return Document{}, errors.New("extra json")
	}
	return file.document()
}

func (file documentFile) document() (Document, error) {
	startDate, ok := ParseDate(file.StartDate)
	if !ok || file.Scale < 0 || file.Scale > 4 || file.Unit == "" {
		return Document{}, errors.New("invalid document")
	}
	startAmount, kind := parseMinor(file.StartAmount, 0)
	if kind != amountOK {
		return Document{}, errors.New("invalid start amount")
	}
	targetAmount, kind := parseMinor(file.TargetAmount, 0)
	if kind != amountOK {
		return Document{}, errors.New("invalid target amount")
	}
	doc := Document{
		Unit: file.Unit, Scale: file.Scale, StartAmount: startAmount, StartDate: startDate, TargetAmount: targetAmount,
	}
	for _, schedule := range file.Schedules {
		amount, kind := parseMinor(schedule.Amount, 0)
		first, ok := ParseDate(schedule.FirstDate)
		if kind != amountOK || !ok || schedule.ID == "" || !validCadence(schedule.Cadence) || amount <= 0 {
			return Document{}, errors.New("invalid schedule")
		}
		doc.Schedules = append(doc.Schedules, Schedule{ID: schedule.ID, Amount: amount, Cadence: schedule.Cadence, FirstDate: first})
	}
	for _, actual := range file.Actuals {
		amount, kind := parseMinor(actual.Amount, 0)
		date, ok := ParseDate(actual.Date)
		if kind != amountOK || !ok || actual.ID == "" || amount <= 0 {
			return Document{}, errors.New("invalid actual")
		}
		item := Actual{ID: actual.ID, Date: date, Amount: amount, ScheduleID: actual.ScheduleID}
		if actual.OccurrenceDate != "" {
			occurrence, ok := ParseDate(actual.OccurrenceDate)
			if !ok {
				return Document{}, errors.New("invalid occurrence")
			}
			item.OccurrenceDate = occurrence
		}
		doc.Actuals = append(doc.Actuals, item)
	}
	for _, observation := range file.Observations {
		amount, kind := parseMinor(observation.Amount, 0)
		date, ok := ParseDate(observation.Date)
		if kind != amountOK || !ok || observation.ID == "" {
			return Document{}, errors.New("invalid observation")
		}
		doc.Observations = append(doc.Observations, Observation{ID: observation.ID, Date: date, Amount: amount})
	}
	return doc, nil
}

func (doc Document) Marshal() ([]byte, error) {
	file := documentFile{
		Unit: doc.Unit, Scale: doc.Scale,
		StartAmount: itoa(doc.StartAmount), StartDate: doc.StartDate.String(),
		TargetAmount: itoa(doc.TargetAmount),
		Schedules:    []scheduleFile{}, Actuals: []actualFile{}, Observations: []observationFile{},
	}
	for _, schedule := range doc.Schedules {
		file.Schedules = append(file.Schedules, scheduleFile{
			ID: schedule.ID, Amount: itoa(schedule.Amount), Cadence: schedule.Cadence, FirstDate: schedule.FirstDate.String(),
		})
	}
	for _, actual := range doc.Actuals {
		item := actualFile{ID: actual.ID, Date: actual.Date.String(), Amount: itoa(actual.Amount)}
		if actual.ScheduleID != "" {
			item.ScheduleID = actual.ScheduleID
			item.OccurrenceDate = actual.OccurrenceDate.String()
		}
		file.Actuals = append(file.Actuals, item)
	}
	for _, observation := range doc.Observations {
		file.Observations = append(file.Observations, observationFile{
			ID: observation.ID, Date: observation.Date.String(), Amount: itoa(observation.Amount),
		})
	}
	return json.Marshal(file)
}

func itoa(value int64) string {
	return strconvFormat(value)
}

func validCadence(value string) bool {
	return value == CadenceWeekly || value == CadenceBiweekly || value == CadenceMonthly
}
