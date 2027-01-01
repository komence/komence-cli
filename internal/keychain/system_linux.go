package keychain

// System is the keychain of this computer.
func System() Store { return SecretTool() }
