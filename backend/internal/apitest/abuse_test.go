package apitest

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"openscum/internal/auth"
	"openscum/internal/config"
)

// Spec 027: the login and the open registration under abuse.

func TestSimultaneousLoginsRespectTheLimit(t *testing.T) {
	env := New(t)
	var wg sync.WaitGroup
	status := make([]int, 30)
	clients := make([]*Client, len(status))
	for i := range clients {
		clients[i] = env.Client()
	}
	for i := range status {
		wg.Go(func() { status[i] = login(clients[i], fmt.Sprintf("n%d@x.com", i), pw).Status })
	}
	wg.Wait()
	count := map[int]int{}
	for _, s := range status {
		count[s]++
	}
	if count[http.StatusUnauthorized] != auth.MaxLoginFailures || count[http.StatusTooManyRequests] != len(status)-auth.MaxLoginFailures { // RF-1
		t.Fatalf("status = %v", count)
	}
}

func TestSimultaneousLoginsOfAnOffice(t *testing.T) {
	env := New(t)
	var wg sync.WaitGroup
	for i := range 12 {
		email := fmt.Sprintf("p%d@x.com", i)
		env.CreateUser(UserSpec{Email: email, Roles: []string{"member"}, Password: pw})
		c := env.Client()
		wg.Go(func() {
			if res := login(c, email, pw); res.Status != http.StatusOK { // RF-2
				t.Errorf("%s = %d", email, res.Status)
			}
		})
	}
	wg.Wait()
}

func TestRegistrationsAreLimited(t *testing.T) {
	env := New(t)
	for i := range auth.MaxRegistrations {
		register(env.Client(), "N", fmt.Sprintf("n%d@x.com", i), pw).Expect(t, http.StatusOK)
	}
	register(env.Client(), "N", "otro@x.com", pw).Expect(t, http.StatusTooManyRequests, "too_many_registrations") // RF-5
	login(env.Client(), "n0@x.com", pw).Expect(t, http.StatusOK)
}

func TestRegistrationConfirmsTheAddress(t *testing.T) {
	env := New(t, func(c *config.Config) { c.Auth.BootstrapAdminEmail = "boss@x.com" })
	smtp := useMail(t, env, env.Admin())
	var cfg auth.ConfigResponse
	env.Client().Get("/api/auth/config").JSON(t, &cfg)
	if !cfg.RegistrationByMail {
		t.Fatal("config does not announce the mail")
	}

	// No session and no password until the link is used (RF-6).
	c := env.Client()
	res := register(c, "Ana", "Ana@x.com", pw).Expect(t, http.StatusAccepted)
	if len(res.Cookies) != 0 {
		t.Fatalf("cookies = %v", res.Cookies)
	}
	c.Get("/api/me").Expect(t, http.StatusUnauthorized)
	login(env.Client(), "ana@x.com", pw).Expect(t, http.StatusUnauthorized)
	first := smtp.Wait(1)[0]
	if first.To != "Ana@x.com" || first.Link() == "" {
		t.Fatalf("mail = %+v", first)
	}

	// Again: a new link, at most 3 an hour (RF-7).
	for range 3 {
		register(env.Client(), "Otra", "ana@x.com", "").Expect(t, http.StatusAccepted)
	}
	last := smtp.Wait(3)[2]
	setPassword(env.Client(), first.Link(), pw).Expect(t, http.StatusBadRequest, "invalid_link")
	setPassword(env.Client(), last.Link(), pw).Expect(t, http.StatusNoContent)
	login(env.Client(), "ana@x.com", pw).Expect(t, http.StatusOK)
	register(env.Client(), "Otra", "ana@x.com", "").Expect(t, http.StatusConflict, "email_conflict")

	// The address of the initial administrator is proven the same way (RF-9).
	register(env.Client(), "Jefa", "boss@x.com", "").Expect(t, http.StatusAccepted)
	if mails := smtp.Wait(4); len(mails) != 4 || mails[3].To != "boss@x.com" {
		t.Fatalf("mails = %d", len(mails))
	}
}

func TestInitialAdministratorComesFromTheServer(t *testing.T) {
	env := New(t, func(c *config.Config) { c.Auth.BootstrapAdminEmail = "boss@x.com" })
	register(env.Client(), "Intruso", " BOSS@x.com ", pw).Expect(t, http.StatusForbidden, "bootstrap_email_reserved") // RF-9

	link, err := env.App.Accounts.AdminLink(context.Background()) // RF-10
	if err != nil || !strings.HasPrefix(link, Origin+"/password#t=") {
		t.Fatalf("link = %q, %v", link, err)
	}
	setPassword(env.Client(), link, pw).Expect(t, http.StatusNoContent)
	setPassword(env.Client(), link, pw).Expect(t, http.StatusBadRequest, "invalid_link")
	var me auth.MeResponse
	login(env.Client(), "boss@x.com", pw).Expect(t, http.StatusOK).JSON(t, &me)
	if !hasRole(me, "admin", "manual") { // RF-11
		t.Fatalf("roles = %+v", me.Roles)
	}
	// It is also the way back in, on the same account.
	again, err := env.App.Accounts.AdminLink(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	setPassword(env.Client(), again, "otra-contrasena-larga").Expect(t, http.StatusNoContent)
	login(env.Client(), "boss@x.com", "otra-contrasena-larga").Expect(t, http.StatusOK)
}
