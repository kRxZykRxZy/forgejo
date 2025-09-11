// Copyright 2025 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: GPL-3.0-or-later

package forgejo_migrations

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"forgejo.org/models/db"
	"forgejo.org/models/forgefed"
	"forgejo.org/models/user"
	"forgejo.org/modules/log"
	"forgejo.org/modules/timeutil"

	"xorm.io/xorm"
)

func ChangeActivityPubUsernameFormat(x *xorm.Engine) error {
	validFediverseUsernamePattern := regexp.MustCompile(`(@[\p{L}\p{M}0-9_\.\-]{1,})(@[\p{L}\p{M}0-9_\.\-]{1,})(:[1-9][0-9]{0,4})?$`)
	// Performs a database transaction only if the SQL operations inside of the iteration don't error.
	return db.WithTx(db.DefaultContext, func(ctx context.Context) error {
		// The transaction is committed only if modifying all federated users is possible.
		return db.Iterate(ctx, nil, func(ctx context.Context, federatedUser *user.FederatedUser) error {
			// localUser represents the "local" representation of an ActivityPub (federated) user
			localUser := &user.User{}
			has, err := db.GetEngine(ctx).ID(federatedUser.UserID).Where("id=?", federatedUser.UserID).Table("user").Get(localUser)
			if err != nil {
				return err
			}

			if !has {
				log.Debug("migration[41]: User missing for federated user: %v", federatedUser)
				err := user.DeleteFederatedUser(ctx, localUser.ID)
				if err != nil {
					return err
				}
			}

			if validFediverseUsernamePattern.MatchString(localUser.Name) {
				log.Warn("migration[41]: FederatedUser was already migrated: %v", federatedUser)
			} else {
				// Copied from models/forgefed/federationhost_repository.go (forgefed.GetFederationHost),
				// minus some validation code for FederationHost which we do not otherwise manipulate here.
				federationHost := new(forgefed.FederationHost)
				has, err := db.GetEngine(ctx).Where("id=?", federatedUser.FederationHostID).Get(federationHost)
				if err != nil {
					return fmt.Errorf("migration[41]: Error while looking up federation host info (for %v): %v", federatedUser, err)
				} else if !has {
					return fmt.Errorf("migration[41]: Federation host for federated user missing: %v", federatedUser)
				}

				// Take part of the username before the first dash, reconstruct the rest
				// of it using whatever we have in FederationHost. Before this migration,
				// usernames of ActivityPub accounts have an expected format of
				// "username-subdomain-domain-tld-port". We don't know how many subdomains
				// there are, but that doesn't matter. We can always get the username unless
				// if the username of an ActivityPub account was manually changed by an admin,
				// in which case they should either delete the account or change it back.
				s := strings.Split(localUser.Name, "-")
				if len(s) == 0 {
					return fmt.Errorf(
						"migration[41]: Username %v belonging to federatedUser %v starts with dash, can't construct new username",
						localUser.Name,
						federatedUser,
					)
				}

				// Were we to create a new account now, would the port have been supplemented?
				// Logic taken from modules/forgefed/actor.go
				var newUsername string
				if (federationHost.HostPort == 443 && federationHost.HostSchema == "https") || (federationHost.HostPort == 80 && federationHost.HostSchema == "http") {
					newUsername = fmt.Sprintf("@%s@%s", s[0], federationHost.HostFqdn)
				} else {
					newUsername = fmt.Sprintf("@%s@%s:%d", s[0], federationHost.HostFqdn, federationHost.HostPort)
				}

				// Implicitly assumes that there won't be a lower name unique constraint violation.
				// Potentially a bit paranoid, but why not?
				userThatShouldntExist := &user.User{}
				lowernameTaken, err := db.GetEngine(ctx).ID(strings.ToLower(newUsername)).Table("user").Get(userThatShouldntExist)
				if err != nil {
					return err
				}
				if lowernameTaken {
					return fmt.Errorf(
						"migration[41]: new username %v for user account with ID %d is already taken by user account with ID %d",
						newUsername,
						localUser.ID,
						userThatShouldntExist.ID,
					)
				}

				// Safe to assume that the following operations should just work now.
				log.Warn("migration[41]: Updating username of user %v with ID %v to: %v", localUser.Name, localUser.ID, newUsername)
				// At this point in time, the display name is the same as the username.
				// This won't be true forever, but might as well do it here now for consistency.
				localUser.FullName = newUsername
				if _, err := db.GetEngine(ctx).ID(localUser.ID).Table("user").Cols("lower_name", "name", "full_name", "updated_unix").Update(&user.User{
					LowerName:   strings.ToLower(newUsername),
					Name:        newUsername,
					FullName:    newUsername,
					UpdatedUnix: timeutil.TimeStampNow(),
				}); err != nil {
					return err
				}
			}

			return nil
		})
	})
}
