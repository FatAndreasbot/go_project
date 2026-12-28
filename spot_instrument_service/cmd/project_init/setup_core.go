package projectinit

func SetupApplictaion() error {
	requestHandler, err := setupHandlers()
	if err != nil {
		return err
	}

	return setupIncomingAdapters(requestHandler)
}
