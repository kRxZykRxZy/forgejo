// Copyright 2023 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"fmt"
	"net/http"
	"path"
	"strconv"
	"testing"

	"forgejo.org/models/db"
	project_model "forgejo.org/models/project"
	repo_model "forgejo.org/models/repo"
	unit_model "forgejo.org/models/unit"
	"forgejo.org/models/unittest"
	user_model "forgejo.org/models/user"
	repo_service "forgejo.org/services/repository"
	"forgejo.org/tests"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrivateRepoProject(t *testing.T) {
	defer tests.PrepareTestEnv(t)()

	// not logged in user
	req := NewRequest(t, "GET", "/user31/-/projects")
	MakeRequest(t, req, http.StatusNotFound)

	sess := loginUser(t, "user1")
	req = NewRequest(t, "GET", "/user31/-/projects")
	sess.MakeRequest(t, req, http.StatusOK)
}

func TestMoveRepoProjectColumns(t *testing.T) {
	defer tests.PrepareTestEnv(t)()

	repo2 := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 2})

	project1 := project_model.Project{
		Title:        "new created project",
		RepoID:       repo2.ID,
		Type:         project_model.TypeRepository,
		TemplateType: project_model.TemplateTypeNone,
	}
	err := project_model.NewProject(db.DefaultContext, &project1)
	require.NoError(t, err)

	for i := 0; i < 3; i++ {
		err = project_model.NewColumn(db.DefaultContext, &project_model.Column{
			Title:     fmt.Sprintf("column %d", i+1),
			ProjectID: project1.ID,
		})
		require.NoError(t, err)
	}

	columns, err := project1.GetColumns(db.DefaultContext)
	require.NoError(t, err)
	assert.Len(t, columns, 3)
	assert.EqualValues(t, 0, columns[0].Sorting)
	assert.EqualValues(t, 1, columns[1].Sorting)
	assert.EqualValues(t, 2, columns[2].Sorting)

	sess := loginUser(t, "user1")
	req := NewRequest(t, "GET", fmt.Sprintf("/%s/projects/%d", repo2.FullName(), project1.ID))
	resp := sess.MakeRequest(t, req, http.StatusOK)
	htmlDoc := NewHTMLParser(t, resp.Body)

	req = NewRequestWithJSON(t, "POST", fmt.Sprintf("/%s/projects/%d/move?_csrf="+htmlDoc.GetCSRF(), repo2.FullName(), project1.ID), map[string]any{
		"columns": []map[string]any{
			{"columnID": columns[1].ID, "sorting": 0},
			{"columnID": columns[2].ID, "sorting": 1},
			{"columnID": columns[0].ID, "sorting": 2},
		},
	})
	sess.MakeRequest(t, req, http.StatusOK)

	columnsAfter, err := project1.GetColumns(db.DefaultContext)
	require.NoError(t, err)
	assert.Len(t, columns, 3)
	assert.Equal(t, columns[1].ID, columnsAfter[0].ID)
	assert.Equal(t, columns[2].ID, columnsAfter[1].ID)
	assert.Equal(t, columns[0].ID, columnsAfter[2].ID)

	require.NoError(t, project_model.DeleteProjectByID(db.DefaultContext, project1.ID))
}

func TestAssignProjectWhenRepositoryUnitOff(t *testing.T) {
	const (
		// repo4 has project unit disabled
		repoID = 4
		// user4 has no projects
		userID = 5
	)

	defer tests.PrepareTestEnv(t)()

	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: repoID})
	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: userID})

	_, issue := testIssueWithBean(t, user.Name, repo.ID, "Hello", "World")
	assert.Nil(t, issue.Project)

	userProject := &project_model.Project{
		Title:        "user4 project",
		OwnerID:      user.ID,
		Type:         project_model.TypeIndividual,
		TemplateType: project_model.TemplateTypeNone,
	}
	require.NoError(t, project_model.NewProject(db.DefaultContext, userProject))

	err := repo_service.UpdateRepositoryUnits(db.DefaultContext, repo, nil,
		[]unit_model.Type{unit_model.TypeProjects})
	require.NoError(t, err)

	issueIndex := strconv.FormatInt(issue.Index, 10)
	issueID := strconv.FormatInt(issue.ID, 10)
	projectID := strconv.FormatInt(userProject.ID, 10)

	session := loginUser(t, user.Name)
	values := map[string]string{
		"_csrf":     GetCSRF(t, session, path.Join(user.Name, repo.Name, "issues", issueIndex)),
		"issue_ids": issueID,
		"id":        projectID,
	}
	req := NewRequestWithValues(t, "POST", path.Join(user.Name, repo.Name, "issues", "projects"), values)
	session.MakeRequest(t, req, http.StatusOK)

	require.NoError(t, issue.LoadProject(db.DefaultContext))
	require.NotNil(t, issue.Project)
	assert.Equal(t, issue.Project.ID, userProject.ID)
}
