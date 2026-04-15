package task

type RecurrenceType string

const (
	RecurrenceDaily RecurrenceType = "daily"
	RecurrenceMonthly RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates" // формат - YYYY-MM-DD
	RecurrenceEvenDays RecurrenceType = "even_days"
	RecurrenceOddDays RecurrenceType = "odd_days"
)

type RecurrenceSettings struct {
	Type RecurrenceType `json:"type"`
	Interval int `json:"interval,omitempty"` // Interval когда юзаем RecurrenceDaily: создавать таску каждые определенное кол-во дней
	DayOfMonth int `json:"day_of_month,omitempty"` // день месяца (1-31)
	SpecificDates []string `json:"specific_dates,omitempty"` // SpecificDates когда юзаем RecurrenceSpecificDates: формат даты - YYYY-MM-DD
}

func (rs RecurrenceSettings) Valid() bool {
	switch rs.Type {
	case RecurrenceDaily:
		return rs.Interval >= 1
	case RecurrenceMonthly:
		return rs.DayOfMonth >= 1 && rs.DayOfMonth <= 31
	case RecurrenceSpecificDates:
		return len(rs.SpecificDates) > 0
	case RecurrenceEvenDays, RecurrenceOddDays:
		return true
	default:
		return false
	}
}
