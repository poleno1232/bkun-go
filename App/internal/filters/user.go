package filters

type UserFilter struct {
	BaseFilter
	ID       *int64  `form:"id" binding:"omitempty"`
	Username *string `form:"username" binding:"omitempty,min=2,max=64"`
	Email    *string `form:"email" binding:"omitempty,email"`
}
