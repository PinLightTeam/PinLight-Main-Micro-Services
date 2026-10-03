package markadmin

// Category — категория меток в представлении админ-панели.
type Category struct {
	ID           uint
	CategoryName string
	Color        string
	Icon         string
	IsActive     bool
}

// UpdateCategory — изменение категории. nil означает «не трогать поле»:
// иначе правка одного цвета затирала бы имя и иконку.
type UpdateCategory struct {
	CategoryName *string
	Color        *string
	Icon         *string
	IsActive     *bool
}

// Mark — метка в представлении админ-панели.
//
// Время приходит строками RFC 3339: разбирать их — забота того, кто
// показывает. Пустая строка означает «нет значения».
type Mark struct {
	ID             uint
	MarkName       string
	AdditionalInfo string

	UserID   uint
	UserName string

	CategoryID    uint
	CategoryName  string
	CategoryColor string
	CategoryIcon  string

	CreatedAt string
	StartAt   string
	EndAt     string

	IsTemp  bool
	IsEnded bool

	Latitude  float64
	Longitude float64

	LikesCount  int64
	SharedCount int64
	PhotosCount uint
}

// ListMarksParams — отбор меток. Нулевое поле не фильтрует.
type ListMarksParams struct {
	Page     int
	PageSize int

	Search     string
	CategoryID uint
	UserID     uint
	// nil — и действующие, и завершённые.
	IsEnded *bool

	// Пустое поле — порядок по умолчанию (новые сверху).
	SortBy   string
	SortDesc bool
}

// MarkPage — страница меток вместе с общим числом по фильтру.
type MarkPage struct {
	Items    []Mark
	Total    int64
	Page     int
	PageSize int
}
