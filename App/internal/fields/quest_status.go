package fields

type QuestStatus string

const (
	QuestStatusActive    = "active"
	QuestStatusUnlisted  = "unlisted"
	QuestStatusAbandoned = "abandoned"
	QuestStatusHiatus    = "hiatus"
	QuestStatusHidden    = "hidden"
)

func (s QuestStatus) IsValid() bool {
	switch s {
	case QuestStatusActive, QuestStatusUnlisted, QuestStatusAbandoned, QuestStatusHiatus, QuestStatusHidden:
		return true
	default:
		return false
	}
}
