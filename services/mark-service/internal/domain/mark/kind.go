package mark

// Kind определяет поведение метки, а не её категорию или срок жизни (MarkType).
type Kind string

const (
	KindPlace         Kind = "place"
	KindParticipation Kind = "participation"
)

func (k Kind) Valid() bool {
	switch k {
	case KindPlace, KindParticipation:
		return true
	}
	return false
}
