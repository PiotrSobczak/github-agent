package it

import (
	"context"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/managed_resources"
	managed_resources_rpc "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/managed_resources/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/testing/testhelpers"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/pkg/agentcfg"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/kubernetes"
)

func TestIntegration(t *testing.T) {
	suite.Run(t, new(integrationSuite))
}

func (s *integrationSuite) TestManagedResources_DefaultTemplateHappyPath() {
	gitalySrv := s.startGitaly(gitalyOptions{})
	s.setupGitLabMocks(gitalySrv, true)
	s.setupGitalyMocksForAgentConfig(&agentcfg.ConfigurationFile{
		Observability: &agentcfg.ObservabilityCF{
			Logging: &agentcfg.LoggingCF{
				Level:     agentcfg.LogLevelEnum_debug,
				GrpcLevel: ptr(agentcfg.LogLevelEnum_debug),
			},
		},
	})
	gitLabSrv := s.startGitLab(gitLabOptions{})

	kas := s.startKAS(kasOptions{
		name:       "kas",
		cfg:        s.baseKASConfig(gitLabSrv),
		gitalyPort: gitalySrv.port,
	})
	s.startAgentk(agentkOptions{
		kasURL: kas.agentServerURL,
		token:  agentkToken1,
		name:   "agent1",
		ns:     s.ns,
	})

	kasAPI := s.clientForKASAPI(kas)
	c := managed_resources_rpc.NewProvisionerClient(kasAPI)

	tpl, err := c.GetDefaultEnvironmentTemplate(s.ctx, &managed_resources_rpc.GetDefaultEnvironmentTemplateRequest{})
	s.Require().NoError(err)
	s.T().Log("Template is:\n", string(tpl.Template.Data))

	info := templatingInfo()
	renderedTpl, err := c.RenderEnvironmentTemplate(s.ctx, &managed_resources_rpc.RenderEnvironmentTemplateRequest{
		Template: tpl.Template,
		Info:     info,
	})
	s.Require().NoError(err)
	s.T().Log("Rendered template is:\n", string(renderedTpl.Template.Data))

	envResp, err := c.EnsureEnvironment(s.ctx, &managed_resources_rpc.EnsureEnvironmentRequest{
		Template: renderedTpl.Template,
		Info:     info,
	})
	s.Require().NoError(err)

	s.assertObjectsExist(envResp.Objects)
	s.Empty(envResp.Errors)

	envResp, err = c.EnsureEnvironment(s.ctx, &managed_resources_rpc.EnsureEnvironmentRequest{
		Template: renderedTpl.Template,
		Info:     info,
	})
	s.Require().NoError(err)
	s.assertObjectsExist(envResp.Objects)
	s.Empty(envResp.Errors)
}

func (s *integrationSuite) TestAgentkConnectsToKas_Simple() {
	gitalySrv := s.startGitaly(gitalyOptions{})
	s.setupGitLabMocks(gitalySrv, true)
	s.setupGitalyMocksForAgentConfig(&agentcfg.ConfigurationFile{
		Observability: &agentcfg.ObservabilityCF{
			Logging: &agentcfg.LoggingCF{
				Level:     agentcfg.LogLevelEnum_debug,
				GrpcLevel: ptr(agentcfg.LogLevelEnum_debug),
			},
		},
	})

	gitLabSrv := s.startGitLab(gitLabOptions{})

	kas := s.startKAS(kasOptions{
		name:       "kas",
		cfg:        s.baseKASConfig(gitLabSrv),
		gitalyPort: gitalySrv.port,
	})

	s.startAgentk(agentkOptions{
		kasURL: kas.agentServerURL,
		token:  agentkToken1,
		name:   "agent1",
		ns:     s.ns,
	})

	k8sClient := s.clientForAgentID(kas, testhelpers.AgentID)
	s.loadTest(k8sClient, 5, 10, 10*time.Millisecond)
}

func (s *integrationSuite) TestAgentkConnectsToKas_RequestToKas2ToKas1ToAgentk() {
	gitalySrv := s.startGitaly(gitalyOptions{})
	s.setupGitLabMocks(gitalySrv, true)
	s.setupGitalyMocksForAgentConfig(&agentcfg.ConfigurationFile{
		Observability: &agentcfg.ObservabilityCF{
			Logging: &agentcfg.LoggingCF{
				Level:     agentcfg.LogLevelEnum_debug,
				GrpcLevel: ptr(agentcfg.LogLevelEnum_debug),
			},
		},
	})

	gitLabSrv := s.startGitLab(gitLabOptions{})

	kasCfg := s.baseKASConfig(gitLabSrv)
	kas1 := s.startKAS(kasOptions{
		name:       "kas1",
		cfg:        kasCfg,
		gitalyPort: gitalySrv.port,
	})
	kas2 := s.startKAS(kasOptions{
		name:       "kas2",
		cfg:        kasCfg,
		gitalyPort: gitalySrv.port,
	})

	s.startAgentk(agentkOptions{
		kasURL: kas1.agentServerURL,
		token:  agentkToken1,
		name:   "agent1",
		ns:     s.ns,
	})

	k8sClient := s.clientForAgentID(kas2, testhelpers.AgentID)
	s.loadTest(k8sClient, 5, 10, 10*time.Millisecond)
}

func (s *integrationSuite) TestKasConnectsToAgentk_Simple() {
	gitalySrv := s.startGitaly(gitalyOptions{})
	s.setupGitLabMocks(gitalySrv, false)
	s.setupGitalyMocksForAgentConfig(&agentcfg.ConfigurationFile{
		Observability: &agentcfg.ObservabilityCF{
			Logging: &agentcfg.LoggingCF{
				Level:     agentcfg.LogLevelEnum_debug,
				GrpcLevel: ptr(agentcfg.LogLevelEnum_debug),
			},
		},
	})

	agentk := s.startAgentk(agentkOptions{
		token: agentkToken1,
		name:  "agent1",
		ns:    s.ns,
	})
	s.setupGitLabMocksForReceptiveAgents(agentk)

	gitLabSrv := s.startGitLab(gitLabOptions{})

	kas := s.startKAS(kasOptions{
		name:       "kas",
		cfg:        s.baseKASConfig(gitLabSrv),
		gitalyPort: gitalySrv.port,
	})

	s.waitForAgentToRegister(kas)

	k8sClient := s.clientForAgentID(kas, testhelpers.AgentID)
	s.loadTest(k8sClient, 5, 10, 10*time.Millisecond)
}

func (s *integrationSuite) loadTest(c kubernetes.Interface, concurrency, requestsPerThread int, delay time.Duration) {
	s.T().Log("Running load test")
	defer s.T().Log("Load test done")

	pods := c.CoreV1().Pods(corev1.NamespaceAll)
	var wg wait.Group
	for range concurrency {
		wg.Start(func() {
			for range requestsPerThread {
				_, err := pods.List(context.Background(), metav1.ListOptions{})
				if err != nil {
					s.Error(err)
				}
				time.Sleep(rand.N(delay))
			}
		})
	}
	wg.Wait()
}

func templatingInfo() *managed_resources.TemplatingInfo {
	return &managed_resources.TemplatingInfo{
		Agent: &managed_resources.Agent{
			Id:   testhelpers.AgentID,
			Name: agentName,
			Url:  "https://gitlab.example.com/agent",
		},
		Environment: &managed_resources.Environment{
			Name: "my great environment",
			Slug: "my-env",
			Url:  "https://gitlab.example.com/env/my-env",
			Tier: "dev",
		},
		Project: &managed_resources.Project{
			Id:   testhelpers.ProjectID,
			Slug: "my-project",
			Path: "my-project",
			Url:  "https://gitlab.example.com/my-project",
		},
		Pipeline: &managed_resources.Pipeline{
			Id: 123,
		},
		Job: &managed_resources.Job{
			Id: 234,
		},
		User: &managed_resources.User{
			Id:       333,
			Username: "neo",
		},
	}
}
