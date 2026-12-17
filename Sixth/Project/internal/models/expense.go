package models

type Category struct {
	ID   int
	Name string
}

type Expense struct {
	ID          int
	Amount      float64
	Description string
	Date        string
	CategoryID  int    // 0 = не задана (для старых записей)
	Category    string // имя категории для отображения (из JOIN)
	UserID      int
}