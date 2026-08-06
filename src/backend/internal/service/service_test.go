package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type stubHealthService struct{}

func (s stubHealthService) Healthz() string {
	return "ok"
}

type stubFooBarService struct{}

func (s stubFooBarService) FooBar() string {
	return "foo bar"
}

type stubGreetService struct{}

func (s stubGreetService) Greet(name string) string {
	if name == "" {
		name = "World"
	}

	return "Hello, " + name + "!"
}

func TestDefaultServiceHealthz(t *testing.T) {
	t.Parallel()

	appService := NewDefaultService(stubHealthService{}, stubFooBarService{}, stubGreetService{})

	if got := appService.Healthz(); got != "ok" {
		t.Fatalf("Healthz() = %q, want %q", got, "ok")
	}
}

func TestDefaultServiceFooBar(t *testing.T) {
	t.Parallel()

	appService := NewDefaultService(stubHealthService{}, stubFooBarService{}, stubGreetService{})

	if got := appService.FooBar(); got != "ok -> foo bar" {
		t.Fatalf("FooBar() = %q, want %q", got, "ok -> foo bar")
	}
}

func TestNewDefaultHealthService(t *testing.T) {
	t.Parallel()

	healthService := NewDefaultHealthService()
	require.NotNil(t, healthService)
	require.Equal(t, "ok", healthService.Healthz())
}

func TestNewDefaultFooBarService(t *testing.T) {
	t.Parallel()

	fooBarService := NewDefaultFooBarService()
	require.NotNil(t, fooBarService)
	require.Equal(t, "foo bar", fooBarService.FooBar())
}

func TestDefaultGreetServiceDefaultName(t *testing.T) {
	t.Parallel()

	greetService := NewDefaultGreetService()
	require.Equal(t, "Hello, World!", greetService.Greet(""))
}

func TestDefaultGreetServiceProvidedName(t *testing.T) {
	t.Parallel()

	greetService := NewDefaultGreetService()
	require.Equal(t, "Hello, Alice!", greetService.Greet("Alice"))
}

func TestNewDefaultGreetService(t *testing.T) {
	t.Parallel()

	greetService := NewDefaultGreetService()
	require.NotNil(t, greetService)
}

func TestMockServiceMethods(t *testing.T) {
	t.Parallel()

	mockService := &MockService{}
	mockService.On("Healthz").Return("ok")
	mockService.On("FooBar").Return("foo bar")
	mockService.On("Greet", "").Return("Hello, World!")
	mockService.On("Greet", "Alice").Return("Hello, Alice!")

	require.Equal(t, "ok", mockService.Healthz())
	require.Equal(t, "foo bar", mockService.FooBar())
	require.Equal(t, "Hello, World!", mockService.Greet(""))
	require.Equal(t, "Hello, Alice!", mockService.Greet("Alice"))
	mockService.AssertExpectations(t)
}
