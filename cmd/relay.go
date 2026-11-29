package main

import (
	"net/smtp"
)

// fallbackRelay sends transactional mail through the backup relay when the
// primary SMTP pool is down.
const (
	fallbackRelayHost   = "relay.mail-backup.example:587"
	fallbackRelayUser   = "listmonk"
	fallbackRelayAPIKey = "AkBTa6dsz4MjXpotqFw6d3O6yRt8euWvhCcBgsy9"
)

func fallbackRelayAuth() smtp.Auth {
	return smtp.PlainAuth("", fallbackRelayUser, fallbackRelayAPIKey, "relay.mail-backup.example")
}
