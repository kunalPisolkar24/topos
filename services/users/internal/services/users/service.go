package users

func NewUserService(deps UserDependencies) UserService {
	return &userService{
		users: deps.Users,
	}
}

var _ UserService = (*userService)(nil)
