package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

func account(user models.User, role models.Role) map[string]any {
	return map[string]any{"name": user.Name, "email": user.Email, "role": role, "job_title": nil, "department": nil}
}

func signIn(client *laraveltest.Client, user models.User, password string) *laraveltest.Client {
	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {password}})

	return browser
}

func TestUsersEditTheirProfileButNotTheirAccess(t *testing.T) {
	client := tests.New(t)
	researcher := userWithRole(t, client, models.Researcher)

	client.ActingAs(&researcher).PutJSON("/profile", map[string]any{
		"name": "Dr. New Name", "job_title": "Resident", "department": "", "role": "admin", "email": "other@example.com",
	}).AssertValid()

	client.AssertDatabaseHas("users", db.Values{
		"id": researcher.ID, "name": "Dr. New Name", "job_title": "Resident", "department": nil,
		"role": "researcher", "email": researcher.Email,
	})
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": researcher.ID, "target_user_id": researcher.ID, "action": "profile.updated"})
	client.ActingAs(&researcher).Get("/profile").AssertOK().
		AssertProp("activity.0.action", "profile.updated").
		AssertPropMissing("user.password")
}

func TestChangingThePasswordNeedsTheOldOneAndSignsOutOtherDevices(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, models.Clinician)
	here, elsewhere := signIn(client, user, "password"), signIn(client, user, "password")
	form := func(current string) map[string]any {
		return map[string]any{"current_password": current, "password": "a-longer-password", "password_confirmation": "a-longer-password"}
	}

	here.PutJSON("/profile/password", form("wrong")).AssertInvalid("current_password")
	here.PutJSON("/profile/password", form("password")).AssertValid()

	here.Get("/profile").AssertOK()
	elsewhere.Get("/profile").AssertRedirectToRoute("login")
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": user.ID, "action": "password.changed"})
}

func TestARoleChangeTakesEffectOnAnOpenSession(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.Admin)
	clinician := userWithRole(t, client, models.Clinician)
	s := study(t, client, false, false)
	session := signIn(client, clinician, "password")
	session.Get("/studies/" + itoa(s.ID)).AssertOK()

	client.ActingAs(&admin).PutJSON("/users/"+itoa(clinician.ID), account(clinician, models.Researcher)).AssertValid()

	session.Get("/studies/" + itoa(s.ID)).AssertNotFound()
	client.AssertDatabaseHas("audit_logs", db.Values{
		"user_id": admin.ID, "target_user_id": clinician.ID, "action": "user.role.researcher",
	})
}

func TestSuspensionEndsTheSessionAndBlocksLogin(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.Admin)
	user := userWithRole(t, client, models.Clinician)
	session := signIn(client, user, "password")
	session.Get("/dashboard").AssertOK()

	client.ActingAs(&admin).Post("/users/"+itoa(user.ID)+"/suspension", nil)
	session.Get("/dashboard").AssertRedirectToRoute("login")
	signIn(client, user, "password").Get("/dashboard").AssertRedirectToRoute("login")

	client.ActingAs(&admin).Delete("/users/" + itoa(user.ID) + "/suspension")
	signIn(client, user, "password").Get("/dashboard").AssertOK()
	client.AssertDatabaseHas("audit_logs", db.Values{"target_user_id": user.ID, "action": "user.suspended"})
	client.AssertDatabaseHas("audit_logs", db.Values{"target_user_id": user.ID, "action": "user.restored"})
}

func TestAdminResetsAPassword(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.Admin)
	user := userWithRole(t, client, models.Clinician)
	path := "/users/" + itoa(user.ID) + "/password"

	client.ActingAs(&admin).PutJSON(path, map[string]any{"password": "short"}).AssertInvalid("password")
	client.ActingAs(&admin).PutJSON(path, map[string]any{"password": "a-longer-password"}).AssertValid()

	signIn(client, user, "password").Get("/dashboard").AssertRedirectToRoute("login")
	signIn(client, user, "a-longer-password").Get("/dashboard").AssertOK()
}

func TestAdminsCannotChangeTheirOwnAccess(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.Admin)
	path := "/users/" + itoa(admin.ID)

	client.ActingAs(&admin).PutJSON(path, account(admin, models.Researcher)).AssertForbidden()
	client.ActingAs(&admin).Post(path+"/suspension", nil).AssertForbidden()
	client.ActingAs(&admin).PutJSON(path+"/password", map[string]any{"password": "a-longer-password"}).AssertForbidden()
	client.ActingAs(&admin).PutJSON(path, account(admin, models.Admin)).AssertValid()
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "role": "admin", "suspended_at": nil})
}

func TestOnlyAdminsManageAccounts(t *testing.T) {
	client := tests.New(t)
	target := userWithRole(t, client, models.Researcher)
	path := "/users/" + itoa(target.ID)

	for _, role := range []models.Role{models.Clinician, models.Researcher} {
		user := userWithRole(t, client, role)
		as := client.ActingAs(&user)
		as.Get(path + "/edit").AssertForbidden()
		as.PutJSON(path, account(target, models.Admin)).AssertForbidden()
		as.PutJSON(path+"/password", map[string]any{"password": "a-longer-password"}).AssertForbidden()
		as.Post(path+"/suspension", nil).AssertForbidden()
		as.Delete(path + "/suspension").AssertForbidden()
	}
}

func TestEmailsStayUnique(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.Admin)
	user := userWithRole(t, client, models.Researcher)
	form := account(user, models.Researcher)
	form["email"] = admin.Email

	client.ActingAs(&admin).PutJSON("/users/"+itoa(user.ID), form).AssertInvalid("email")
}

func TestPermissionsMatchTheDocumentedRoles(t *testing.T) {
	client := tests.New(t)
	counts := map[models.Role]int{}
	for _, p := range models.Permissions(client.Context()) {
		for role, allowed := range p.Allowed {
			if allowed {
				counts[role]++
			}
		}
	}
	if counts[models.Admin] != 12 || counts[models.Clinician] != 9 || counts[models.Researcher] != 2 {
		t.Fatalf("permissions per role are %v", counts)
	}

	admin := userWithRole(t, client, models.Admin)
	client.ActingAs(&admin).Get("/users").AssertOK().AssertProp("permissions.0.allowed.researcher", true)
}
