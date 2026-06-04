package main

import (
	"context"
	"time"
)

const activationEmailTimeout = 15 * time.Second

// sendActivationEmailAsync delivers the activation message without blocking the HTTP handler.
// Failures are logged only; the caller should already have returned 201/202.
func (app *application) sendActivationEmailAsync(userID int64, email, plaintextToken string) {
	go func() {
		defer func() {
			if v := recover(); v != nil {
				app.logger.Error("activation email panic", "user_id", userID, "err", v)
			}
		}()

		ctx, cancel := context.WithTimeout(context.Background(), activationEmailTimeout)
		defer cancel()

		if err := app.mailer.SendActivationEmail(ctx, email, plaintextToken); err != nil {
			app.logger.Error("activation email failed",
				"user_id", userID,
				"email", email,
				"err", err,
			)
			return
		}

		app.logger.Info("activation email sent", "user_id", userID, "email", email)
	}()
}
