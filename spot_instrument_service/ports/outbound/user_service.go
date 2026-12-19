package outbound

type UserServicePort interface {
	GetUserPermissions()

	CreatePermission()
}
