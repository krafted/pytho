package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
	"go.laravel.com/laraveltest"
)

func register(t *testing.T) (*laraveltest.Client, string) {
	t.Helper()
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":                  {"Ada Lovelace"},
		"username":              {"ada"},
		"email":                 {"ada@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
		"terms":                 {"1"},
	}).AssertRedirect("/").AssertAuthenticated()

	return client, "ada"
}

func TestGuestsSeeTheLandingPage(t *testing.T) {
	tests.New(t).Get("/").AssertOK().AssertInertia("Landing")
}

func TestTryOpensTheEditor(t *testing.T) {
	tests.New(t).Get("/?try").AssertOK().AssertInertia("Pen").AssertPropMissing("pen.slug")
}

func TestPublicPagesRender(t *testing.T) {
	client := tests.New(t)
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
	client.Get("/terms").AssertOK().AssertInertia("TermsOfService")
	client.Get("/privacy").AssertOK().AssertInertia("PrivacyPolicy")
}

func TestUnknownPagesAre404(t *testing.T) {
	client := tests.New(t)
	client.Get("/does-not-exist").AssertNotFound()
	client.Get("/@nobody").AssertNotFound()
	client.Get("/a/b").AssertNotFound()
}

func TestSettingsRequireLogin(t *testing.T) {
	tests.New(t).Get("/settings/profile").AssertRedirect("/login")
}

func TestUsersCanLogInWithTheirUsername(t *testing.T) {
	client, username := register(t)
	client.Post("/logout", nil).AssertGuest()
	client.Post("/login", url.Values{"username": {username}, "password": {"wrong-password"}}).AssertGuest()
	client.Post("/login", url.Values{"username": {username}, "password": {"password123"}}).AssertRedirect("/").AssertAuthenticated()
}

func TestSavingOpeningAndSearchingAPen(t *testing.T) {
	client, username := register(t)

	client.Post("/", url.Values{
		"slug":        {"hello-pen"},
		"title":       {"Hello pen"},
		"content":     {"print('hi')"},
		"description": {"says hi"},
		"visibility":  {"public"},
	}).AssertRedirect("/hello-pen")

	client.Get("/hello-pen").AssertOK().AssertInertia("Pen").
		AssertProp("pen.title", "Hello pen").AssertProp("isCreator", true)

	client.Get("/@"+username).AssertOK().AssertInertia("Profile").AssertProp("profile.username", username)

	client.Post("/logout", nil)
	client.Get("/hello-pen").AssertOK().AssertProp("isCreator", false)
	client.GetJSON("/search?search=hello").AssertOK().AssertSee("hello-pen")
}

func TestPrivatePensAreHiddenFromOthers(t *testing.T) {
	client, _ := register(t)
	client.Post("/", url.Values{"slug": {"secret"}, "content": {"x = 1"}, "visibility": {"private"}}).AssertRedirect("/secret")

	other := client.Create(factories.User)
	client.ActingAs(&other).Get("/secret").AssertForbidden()
}

func TestRegisterPageOffersTheTermsCheckbox(t *testing.T) {
	tests.New(t).Get("/register").AssertOK().AssertInertia("Auth/Register").
		AssertProp("jetstream.hasTermsAndPrivacyPolicyFeature", true)
}

func TestRegistrationRequiresAcceptingTheTerms(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":                  {"Grace Hopper"},
		"username":              {"grace"},
		"email":                 {"grace@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertGuest()
}
