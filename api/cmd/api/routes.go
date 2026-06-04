package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()

	router.NotFound = http.HandlerFunc(app.notFoundResponse)
	router.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowedResponse)

	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthcheck)

	// Hiraga
	router.HandlerFunc(http.MethodGet, "/v1/hiragana", app.listHiraganaHandler)
	router.HandlerFunc(http.MethodPost, "/v1/hiragana", app.requirePermission("admin", app.createHiraganaHandler))
	router.HandlerFunc(http.MethodGet, "/v1/hiragana/:id", app.requirePermission("hiragana:read", app.showHiraganaHandler))
	router.HandlerFunc(http.MethodPatch, "/v1/hiragana/:id", app.requirePermission("admin", app.updateHiraganaHandler))
	router.HandlerFunc(http.MethodDelete, "/v1/hiragana/:id", app.requirePermission("admin", app.deleteHiraganaHandler))

	// Katakana
	router.HandlerFunc(http.MethodGet, "/v1/katakana", app.listKatakanaHandler)
	router.HandlerFunc(http.MethodPost, "/v1/katakana", app.requirePermission("admin", app.createKatakanaHandler))
	router.HandlerFunc(http.MethodGet, "/v1/katakana/:id", app.requirePermission("Katakana:read", app.showKatakanaHandler))
	router.HandlerFunc(http.MethodPatch, "/v1/katakana/:id", app.requirePermission("admin", app.updateKatakanaHandler))
	router.HandlerFunc(http.MethodDelete, "/v1/katakana/:id", app.requirePermission("admin", app.deleteKatakanaHandler))

	// Users
	router.HandlerFunc(http.MethodGet, "/v1/users", app.requireAdmin(app.listUsersHandler))
	router.HandlerFunc(http.MethodPost, "/v1/users", app.registerUserHandler)
	router.HandlerFunc(http.MethodPut, "/v1/users/activated", app.activateUserHandler)
	router.HandlerFunc(http.MethodGet, "/v1/users/me", app.getMeHandler)
	router.HandlerFunc(http.MethodPost, "/v1/tokens/authentication", app.createAuthenticationTokenHandler)
	router.HandlerFunc(http.MethodPost, "/v1/tokens/refresh", app.refreshAuthenticationTokenHandler)
	router.HandlerFunc(http.MethodPost, "/v1/tokens/activation", app.resendActivationTokenHandler)

	// Permissions
	router.HandlerFunc(http.MethodGet, "/v1/admin/permissions", app.requireAuthenticatedUser(app.requirePermission("admin", app.listPermissionsHandler)))
	router.HandlerFunc(http.MethodGet, "/v1/admin/users/permissions", app.requireAuthenticatedUser(app.requirePermission("admin", app.getUserPermissionsHandler)))
	router.HandlerFunc(http.MethodPut, "/v1/admin/users/permissions", app.requireAuthenticatedUser(app.requirePermission("admin", app.updateUserPermissionsHandler)))

	// Words
	router.HandlerFunc(http.MethodGet, "/v1/words", app.listWordsHandler)
	router.HandlerFunc(http.MethodPost, "/v1/words", app.requireAdmin(app.createWordHandler))
	router.HandlerFunc(http.MethodGet, "/v1/words/:id", app.requireAdmin(app.showWordHandler))
	router.HandlerFunc(http.MethodPut, "/v1/words/:id", app.requireAdmin(app.updateWordHandler))
	router.HandlerFunc(http.MethodDelete, "/v1/words/:id", app.requireAdmin(app.deleteWordHandler))

	// User_words
	router.HandlerFunc(http.MethodGet, "/v1/me/words", app.requireAuthenticatedUser(app.showMyWordsList))
	router.HandlerFunc(http.MethodPost, "/v1/me/words", app.requireAuthenticatedUser(app.addToMyWordList))
	router.HandlerFunc(http.MethodDelete, "/v1/me/words/:id", app.requireAuthenticatedUser(app.delFromMyWordList))

	// Collections
	router.HandlerFunc(http.MethodGet, "/v1/collections", app.requireAuthenticatedUser(app.listCollectionHandler))
	router.HandlerFunc(http.MethodPost, "/v1/collections", app.requireAuthenticatedUser(app.createCollectionHandler))
	router.HandlerFunc(http.MethodGet, "/v1/collections/:id", app.requireAuthenticatedUser(app.showCollectionHandler))
	router.HandlerFunc(http.MethodPatch, "/v1/collections/:id", app.requireAuthenticatedUser(app.updateCollectionHandler))
	router.HandlerFunc(http.MethodDelete, "/v1/collections/:id", app.requireAuthenticatedUser(app.deleteCollectionHandler))

	// Collection_words
	router.HandlerFunc(http.MethodGet, "/v1/collections/:id/words", app.requireAuthenticatedUser(app.listCollectionWordsHandler))
	router.HandlerFunc(http.MethodPost, "/v1/collections/:id/words", app.requireAuthenticatedUser(app.addWordToCollectionHandler))

	return app.recoverPanic(app.enableCORS(app.rateLimit(app.authenticate(router))))
}
