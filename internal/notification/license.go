package notification

func ExpiredLicense(message string) {
	if message == "LICENSE_EXPIRED" {
		Notify("IDLB", "Program lisanslarınızı yenilemek için yöneticinizle iletişime geçin.")
	}

	if message == "LICENSE_NOT_FOUND_OR_DELETED" {
		Notify("IDLB", "Program lisanslarınızı yenilemek için yöneticinizle iletişime geçin.")
	}
}
