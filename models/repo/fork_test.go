// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo_test

import (
	"testing"

	"forgejo.org/models/db"
	repo_model "forgejo.org/models/repo"
	"forgejo.org/models/unittest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUserFork(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())

	// User13 has repo 11 forked from repo10
	repo, err := repo_model.GetRepositoryByID(db.DefaultContext, 10)
	require.NoError(t, err)
	assert.NotNil(t, repo)
	repo, err = repo_model.GetUserFork(db.DefaultContext, repo.ID, 13)
	require.NoError(t, err)
	assert.NotNil(t, repo)

	repo, err = repo_model.GetRepositoryByID(db.DefaultContext, 9)
	require.NoError(t, err)
	assert.NotNil(t, repo)
	repo, err = repo_model.GetUserFork(db.DefaultContext, repo.ID, 13)
	require.NoError(t, err)
	assert.Nil(t, repo)
}

func TestGetUserForkLax(t *testing.T) {
	defer unittest.OverrideFixtures("models/repo/TestGetUserFork")()
	require.NoError(t, unittest.PrepareTestDatabase())

	// User13 has repo 11 forked from repo10
	repo10, err := repo_model.GetRepositoryByID(db.DefaultContext, 10)
	require.NoError(t, err)
	assert.NotNil(t, repo10)
	repo11, err := repo_model.GetUserForkLax(db.DefaultContext, repo10, 13)
	require.NoError(t, err)
	assert.NotNil(t, repo11)
	assert.Equal(t, int64(11), repo11.ID)
	assert.Equal(t, int64(10), repo11.ForkID)

	// user13 does not have a fork of repo9
	repo9, err := repo_model.GetRepositoryByID(db.DefaultContext, 9)
	require.NoError(t, err)
	assert.NotNil(t, repo9)
	fork, err := repo_model.GetUserForkLax(db.DefaultContext, repo9, 13)
	require.NoError(t, err)
	assert.Nil(t, fork)

	// User15 has repo id 64 forked from repo10, which counts as a fork of repo11 since they have a common base
	fork, err = repo_model.GetUserForkLax(db.DefaultContext, repo11, 15)
	require.NoError(t, err)
	assert.NotNil(t, fork)
	assert.Equal(t, int64(64), fork.ID)
	assert.Equal(t, int64(10), fork.ForkID)
}

func TestHasForkedRepoLax(t *testing.T) {
	defer unittest.OverrideFixtures("models/repo/TestGetUserFork")()
	require.NoError(t, unittest.PrepareTestDatabase())

	// User13 has repo 11 forked from repo10
	repo10, err := repo_model.GetRepositoryByID(db.DefaultContext, 10)
	require.NoError(t, err)
	assert.NotNil(t, repo10)
	hasFork := repo_model.HasForkedRepoLax(db.DefaultContext, 13, repo10)
	require.True(t, hasFork)

	// user13 does not have a fork of repo9
	repo9, err := repo_model.GetRepositoryByID(db.DefaultContext, 9)
	require.NoError(t, err)
	assert.NotNil(t, repo9)
	hasFork = repo_model.HasForkedRepoLax(db.DefaultContext, 13, repo9)
	require.False(t, hasFork)

	// User15 has repo id 64 forked from repo10, which counts as a fork of repo11 since they have a common base
	repo11, err := repo_model.GetRepositoryByID(db.DefaultContext, 11)
	require.NoError(t, err)
	hasFork = repo_model.HasForkedRepoLax(db.DefaultContext, 15, repo11)
	require.True(t, hasFork)
	require.NoError(t, err)
}
