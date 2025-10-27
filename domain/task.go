package domain

type Task struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Title       string `gorm:"size:255;not null" json:"title"`
	Description string `gorm:"type:text" json:"description"`
	Completed   bool   `gorm:"default:false" json:"completed"`
	UserID      uint   `gorm:"not null;index" json:"user_id"`
	User        User   `gorm:"foreignKey:UserID" json:"-"`
}

type TaskRepository interface {
	Create(task *Task) error
	FindByID(id uint) (*Task, error)
	FindByUserID(userID uint) ([]Task, error)
	Update(task *Task) error
	Delete(id uint) error
}