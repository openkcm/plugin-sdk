package keystore

// PermissionSet declares the permissions that the keystore provider's key
// management principal requires at a given version. The Version is used to
// decide whether to trigger a reconcile.
type PermissionSet struct {
	Version     uint32
	Permissions []string
}
