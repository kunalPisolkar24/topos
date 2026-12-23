package users_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	usersvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/users"
)

var errUnused = errors.New("unused fake call")

type fakeUsers struct {
	user      usersmodels.User
	getErr    error
	updateErr error
	updated   *usersrepo.UpdateUserProfileInput
}

func (f *fakeUsers) GetUserByID(_ context.Context, id uuid.UUID) (usersmodels.User, error) {
	if f.getErr != nil {
		return usersmodels.User{}, f.getErr
	}
	if f.user.ID != id {
		return usersmodels.User{}, errUnused
	}
	return f.user, nil
}

func (f *fakeUsers) GetUserByEmail(context.Context, string) (usersmodels.User, error) {
	return usersmodels.User{}, errUnused
}

func (f *fakeUsers) GetUserByUsername(context.Context, string) (usersmodels.User, error) {
	return usersmodels.User{}, errUnused
}

func (f *fakeUsers) GetCredentialsByEmail(context.Context, string) (usersmodels.Credentials, error) {
	return usersmodels.Credentials{}, errUnused
}

func (f *fakeUsers) UpdateUserProfile(_ context.Context, in usersrepo.UpdateUserProfileInput) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	f.updated = &in
	if in.Username != "" {
		f.user.Username = in.Username
	}
	if in.Name != "" {
		f.user.Name = sql.NullString{String: in.Name, Valid: true}
	}
	if in.FirstName != "" {
		f.user.FirstName = sql.NullString{String: in.FirstName, Valid: true}
	}
	if in.LastName != "" {
		f.user.LastName = sql.NullString{String: in.LastName, Valid: true}
	}
	if in.AvatarURL != "" {
		f.user.AvatarURL = sql.NullString{String: in.AvatarURL, Valid: true}
	}
	if in.Bio != "" {
		f.user.Bio = sql.NullString{String: in.Bio, Valid: true}
	}
	if in.BannerURL != "" {
		f.user.BannerURL = sql.NullString{String: in.BannerURL, Valid: true}
	}
	return nil
}

func (f *fakeUsers) SetEmailVerified(context.Context, uuid.UUID, time.Time) error {
	return errUnused
}

func newService(fake *fakeUsers) usersvc.UserService {
	return usersvc.NewUserService(usersvc.UserDependencies{Users: fake})
}

func testUser(id uuid.UUID) usersmodels.User {
	return usersmodels.User{
		ID: id, Email: "ada@example.com", Username: "ada_lovelace",
		Name: sql.NullString{String: "Ada Lovelace", Valid: true},
	}
}

func TestGetMeReturnsStoredUser(t *testing.T) {
	id := uuid.New()
	svc := newService(&fakeUsers{user: testUser(id)})

	user, err := svc.GetMe(context.Background(), id)
	if err != nil {
		t.Fatalf("GetMe: %v", err)
	}
	if user.ID != id || user.Email != "ada@example.com" {
		t.Fatalf("GetMe = %+v, want the stored user", user)
	}
}

func TestGetMePropagatesError(t *testing.T) {
	boom := errors.New("store down")
	svc := newService(&fakeUsers{getErr: boom})

	if _, err := svc.GetMe(context.Background(), uuid.New()); !errors.Is(err, boom) {
		t.Fatalf("GetMe error = %v, want %v", err, boom)
	}
}

func TestUpdateProfileTrimsNormalizesAndPersists(t *testing.T) {
	id := uuid.New()
	fake := &fakeUsers{user: testUser(id)}
	svc := newService(fake)

	user, err := svc.UpdateProfile(context.Background(), id, usersvc.UpdateProfileInput{
		Username:  " Grace_Hopper ",
		FirstName: " Grace ",
		LastName:  " Hopper ",
		AvatarURL: " https://example.com/a.png ",
		Bio:       " compiler pioneer ",
	})
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if fake.updated == nil {
		t.Fatal("UpdateUserProfile was not called")
	}
	if fake.updated.Username != "grace_hopper" || fake.updated.Name != "Grace Hopper" {
		t.Fatalf("repo input = %+v, want normalized username and joined name", *fake.updated)
	}
	if user.Username != "grace_hopper" || user.Name.String != "Grace Hopper" ||
		user.Bio.String != "compiler pioneer" || user.AvatarURL.String != "https://example.com/a.png" {
		t.Fatalf("updated user = %+v, want trimmed/normalized fields persisted", user)
	}
}

func TestUpdateProfileEmptyUsernameKeepsCurrent(t *testing.T) {
	id := uuid.New()
	fake := &fakeUsers{user: testUser(id)}
	svc := newService(fake)

	user, err := svc.UpdateProfile(context.Background(), id, usersvc.UpdateProfileInput{
		FirstName: "Grace", LastName: "Hopper",
	})
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if fake.updated == nil || fake.updated.Username != "" {
		t.Fatalf("repo input = %+v, want empty username (keep current)", fake.updated)
	}
	if user.Username != "ada_lovelace" {
		t.Fatalf("username = %q, want unchanged", user.Username)
	}
}

func TestUpdateProfileValidation(t *testing.T) {
	valid := usersvc.UpdateProfileInput{FirstName: "Grace", LastName: "Hopper"}
	cases := map[string]usersvc.UpdateProfileInput{
		"empty first name":      {FirstName: "", LastName: "Hopper"},
		"blank last name":       {FirstName: "Grace", LastName: "  "},
		"overlong first name":   {FirstName: strings.Repeat("a", 51), LastName: "Hopper"},
		"invalid username":      {FirstName: "Grace", LastName: "Hopper", Username: "bad name!"},
		"short username":        {FirstName: "Grace", LastName: "Hopper", Username: "ab"},
		"overlong bio":          {FirstName: "Grace", LastName: "Hopper", Bio: strings.Repeat("b", 281)},
		"avatar not http":       {FirstName: "Grace", LastName: "Hopper", AvatarURL: "ftp://example.com/a.png"},
		"overlong banner url":   {FirstName: "Grace", LastName: "Hopper", BannerURL: "https://" + strings.Repeat("c", 2048)},
		"valid baseline sanity": valid,
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			fake := &fakeUsers{user: testUser(uuid.New())}
			svc := newService(fake)

			_, err := svc.UpdateProfile(context.Background(), fake.user.ID, in)
			if name == "valid baseline sanity" {
				if err != nil {
					t.Fatalf("UpdateProfile(valid) = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, services.ErrInvalidInput) {
				t.Fatalf("UpdateProfile error = %v, want ErrInvalidInput", err)
			}
			if fake.updated != nil {
				t.Fatal("UpdateUserProfile called despite invalid input")
			}
		})
	}
}

func TestUpdateProfilePropagatesRepoErrors(t *testing.T) {
	boom := errors.New("store down")

	t.Run("update failure", func(t *testing.T) {
		fake := &fakeUsers{user: testUser(uuid.New()), updateErr: boom}
		svc := newService(fake)

		_, err := svc.UpdateProfile(context.Background(), fake.user.ID, usersvc.UpdateProfileInput{
			FirstName: "Grace", LastName: "Hopper",
		})
		if !errors.Is(err, boom) {
			t.Fatalf("UpdateProfile error = %v, want %v", err, boom)
		}
	})

	t.Run("reread failure", func(t *testing.T) {
		fake := &fakeUsers{user: testUser(uuid.New()), getErr: boom}
		svc := newService(fake)

		_, err := svc.UpdateProfile(context.Background(), fake.user.ID, usersvc.UpdateProfileInput{
			FirstName: "Grace", LastName: "Hopper",
		})
		if !errors.Is(err, boom) {
			t.Fatalf("UpdateProfile error = %v, want %v", err, boom)
		}
		if fake.updated == nil {
			t.Fatal("UpdateUserProfile was not called before the reread failed")
		}
	})
}
