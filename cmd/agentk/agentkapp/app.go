package agentkapp

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/ash2k/stager"
	"github.com/bufbuild/protovalidate-go"
	"github.com/coder/websocket"
	"github.com/go-logr/logr"
	grpc_prometheus "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/spf13/cobra"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/cmd"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/api"
	agent_configuration_agent "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/agent_configuration/agent"
	agent_configuration_rpc "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/agent_configuration/rpc"
	agent_registrar_agent "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/agent_registrar/agent"
	agentk2kas_tunnel_agent "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/agentk2kas_tunnel/agent"
	flux_agent "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/flux/agent"
	gitlab_access_agent "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/gitlab_access/agent"
	gitlab_access_rpc "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/gitlab_access/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/gitops/agent/manifestops"
	google_profiler_agent "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/google_profiler/agent"
	kas2agentk_tunnel_agent "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/kas2agentk_tunnel/agent"
	kas2agentk_tunnel_router "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/kas2agentk_tunnel/router"
	kubernetes_api_agent "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/kubernetes_api/agent"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/modagent"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/modshared"
	observability_agent "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/observability/agent"
	remote_development_agent "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/remote_development/agent"
	starboard_vulnerability "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/starboard_vulnerability/agent"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/errz"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/grpctool"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/httpz"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/logz"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/metric"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/prototool"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/retry"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/syncz"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/tlstool"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/wstunnel"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tunnel/tunserver"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/pkg/agentcfg"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/pkg/entity"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel"
	otelmetric "go.opentelemetry.io/otel/metric"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/encoding/gzip"
	"google.golang.org/grpc/grpclog"
	"google.golang.org/grpc/keepalive"
	core_v1 "k8s.io/api/core/v1"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/client-go/kubernetes/scheme"
	client_core_v1 "k8s.io/client-go/kubernetes/typed/core/v1"
	"k8s.io/client-go/tools/record"
	"k8s.io/klog/v2"
	"k8s.io/kubectl/pkg/cmd/util"
)

const (
	defaultLogLevel     agentcfg.LogLevelEnum = 0 // whatever is 0 is the default value
	defaultGRPCLogLevel                       = agentcfg.LogLevelEnum_error

	defaultAPIListenNetwork = "tcp"

	defaultPrivateAPIListenNetwork = "tcp"
	defaultPrivateAPIListenAddress = ":8081"

	defaultObservabilityListenNetwork = "tcp"
	defaultObservabilityListenAddress = ":8080"
	agentName                         = "gitlab-agent"

	envVarPodNamespace       = "POD_NAMESPACE"
	envVarPodName            = "POD_NAME"
	envVarPodLabelSelector   = "POD_SELECTOR_LABELS"
	envVarServiceAccountName = "SERVICE_ACCOUNT_NAME"
	envVarAgentkToken        = "AGENTK_TOKEN"
	envVarGRPCLogLevel       = "GRPC_GO_LOG_SEVERITY_LEVEL" // intentionally the same name as gRPC uses
	envVarLogLevel           = "LOG_LEVEL"

	getConfigurationInitBackoff   = 10 * time.Second
	getConfigurationMaxBackoff    = 5 * time.Minute
	getConfigurationResetDuration = 10 * time.Minute
	getConfigurationBackoffFactor = 2.0
	getConfigurationJitter        = 1.0

	routingAttemptInterval      = 50 * time.Millisecond
	routingInitBackoff          = 100 * time.Millisecond
	routingMaxBackoff           = 1 * time.Second
	routingResetDuration        = 10 * time.Second
	routingBackoffFactor        = 2.0
	routingJitter               = 1.0
	routingTunnelFindTimeout    = 20 * time.Second
	routingTryNewAgentkInterval = 10 * time.Millisecond
)

type obsTools struct {
	reg              *prometheus.Registry
	tp               trace.TracerProvider
	mp               otelmetric.MeterProvider
	p                propagation.TextMapPropagator
	streamProm       grpc.StreamServerInterceptor
	unaryProm        grpc.UnaryServerInterceptor
	streamClientProm grpc.StreamClientInterceptor
	unaryClientProm  grpc.UnaryClientInterceptor
}

type App struct {
	Log                *slog.Logger
	LogLevel           *slog.LevelVar
	GRPCLogLevel       *slog.LevelVar
	AgentMeta          *entity.AgentMeta
	AgentID            *syncz.ValueHolder[int64]
	GitLabExternalURL  *syncz.ValueHolder[url.URL]
	ServiceAccountName string

	// KASAddress specifies the address of kas.
	// This field is used as a flag. If set, agentk is in the agentk->kas communication mode.
	// If not set, kas->agentk mode is activated.
	KASAddress       string
	KASCACertFile    string
	KASHeaders       []string
	KASSkipTLSVerify bool
	KASTLSServerName string

	APIListenNetwork string
	APIListenAddress string
	APICertFile      string
	APIKeyFile       string
	APIJWTFile       string
	APICACertFile    string
	APIMTLS          bool

	PrivateAPIListenNetwork string
	PrivateAPIListenAddress string
	PrivateAPICertFile      string
	PrivateAPIKeyFile       string
	PrivateAPICACertFile    string
	PrivateAPIJWTFile       string

	ObservabilityListenNetwork string
	ObservabilityListenAddress string
	ObservabilityCertFile      string
	ObservabilityKeyFile       string

	TokenFile       string
	AgentToken      api.AgentToken
	K8sClientGetter genericclioptions.RESTClientGetter
}

func (a *App) Run(ctx context.Context) (retErr error) {
	// podID is used to distinguish agentk pods from each other.
	podID := rand.Int64() //nolint: gosec
	ot, stop, err := a.constructObservabilityTools()
	if err != nil {
		return err
	}
	defer errz.SafeCall(stop, &retErr)

	// Construct Kubernetes tools.
	k8sFactory := util.NewFactory(a.K8sClientGetter)
	kubeClient, err := k8sFactory.KubernetesClientSet()
	if err != nil {
		return err
	}

	v, err := protovalidate.New()
	if err != nil {
		return err
	}

	// Construct event recorder
	eventBroadcaster := record.NewBroadcaster()
	eventRecorder := eventBroadcaster.NewRecorder(scheme.Scheme, core_v1.EventSource{Component: agentName})

	// Construct leader runner
	lr := newLeaderRunner(&leaseLeaderElector{
		namespace: a.AgentMeta.PodNamespace,
		name: func(ctx context.Context) (string, error) {
			id, err := a.AgentID.Get(ctx) //nolint: govet
			if err != nil {
				return "", err
			}
			// We use agent id as part of lock name so that agentk Pods of different id don't compete with
			// each other. Only Pods with same agent id should compete for a lock. Put differently, agentk Pods
			// with same agent id have the same lock name but with different id have different lock name.
			return fmt.Sprintf("agent-%d-lock", id), nil
		},
		identity:           a.AgentMeta.PodName,
		coordinationClient: kubeClient.CoordinationV1(),
		eventRecorder:      eventRecorder,
	})

	rpcAPIFactory := a.newRPCAPIFactory()

	// ========= things that depend on the mode of operation of the reverse tunnel: kas->agentk / agentk->kas :: START
	var kasConn grpc.ClientConnInterface
	var apiServer grpctool.GRPCServer
	var apiServerStart func(stager.Stage)
	var privateAPIServerStart func(stager.Stage)
	var registerKASAPI func(*grpc.ServiceDesc)
	var tunnelFactory modagent.Factory
	var runQuerier func(ctx context.Context) error

	if a.KASAddress == "" {
		var err error //nolint:govet
		sharedAPI := &agentSharedAPI{}

		apiSrv, err := newListenAPIServer( //nolint:contextcheck
			a.Log, ot, rpcAPIFactory,
			a.APIListenNetwork, a.APIListenAddress,
			a.APICertFile, a.APIKeyFile,
			a.APIJWTFile, api.JWTKAS, api.JWTAgentk,
			a.APICACertFile, a.APIMTLS,
			v,
		)
		if err != nil {
			return fmt.Errorf("API server: %w", err)
		}

		privateSrv, err := newPrivateAPIServer( //nolint:contextcheck
			a.Log,
			ot,
			modshared.APIToErrReporter(sharedAPI),
			rpcAPIFactory,
			v,
			a.agentkName(),
			a.PrivateAPIListenNetwork, a.PrivateAPIListenAddress,
			a.PrivateAPICertFile, a.PrivateAPIKeyFile, a.PrivateAPICACertFile,
			a.PrivateAPIJWTFile,
		)
		if err != nil {
			return fmt.Errorf("private API server: %w", err)
		}
		defer errz.SafeClose(privateSrv, &retErr)

		podLabelSelector := os.Getenv(envVarPodLabelSelector)
		a.Log.Info("Using Pod label selector to find agentk Pods within the namespace",
			logz.PodNamespace(a.AgentMeta.PodNamespace), logz.LabelSelector(podLabelSelector))
		gq := kas2agentk_tunnel_router.NewGatewayURLQuerier(
			kubeClient,
			a.AgentMeta.PodNamespace,
			podLabelSelector,
			privateSrv.ownURLScheme,
			privateSrv.ownURLPort,
		)
		registry := kas2agentk_tunnel_router.NewRegistry(a.Log)
		plugin := &kas2agentk_tunnel_router.Plugin{
			Registry:         registry,
			AgentkPool:       privateSrv.agentkPool,
			GatewayQuerier:   gq,
			API:              sharedAPI,
			OwnPrivateAPIURL: privateSrv.ownURL,
			Creds:            grpctool.NewTokenCredentials(a.AgentToken, true),
			PollConfig: retry.NewPollConfigFactory(routingAttemptInterval, retry.NewExponentialBackoffFactory(
				routingInitBackoff,
				routingMaxBackoff,
				routingResetDuration,
				routingBackoffFactor,
				routingJitter,
			)),
			TryNewGatewayInterval: routingTryNewAgentkInterval,
			TunnelFindTimeout:     routingTunnelFindTimeout,
		}
		kasConn = &tunserver.RoutingClientConn{
			Log:    a.Log,
			API:    sharedAPI,
			Plugin: plugin,
		}
		apiServer = apiSrv.server
		apiServerStart = apiSrv.Start
		privateAPIServerStart = privateSrv.Start
		registerKASAPI = (&tunserver.Router{
			Plugin:           plugin,
			PrivateAPIServer: privateSrv.server,
		}).RegisterTunclientAPI
		tunnelFactory = &kas2agentk_tunnel_agent.Factory{
			Registry: registry,
		}
		runQuerier = gq.Run
	} else {
		var err error //nolint:govet
		// Construct gRPC connection to gitlab-kas
		realKASConn, err := a.constructKASConnection(ot, v)
		if err != nil {
			return err
		}
		defer errz.SafeClose(realKASConn, &retErr)

		// Construct in-mem API gRPC server
		apiSrv, err := newInMemAPIServer(ot, rpcAPIFactory, v)
		if err != nil {
			return fmt.Errorf("in-mem API server: %w", err)
		}
		defer errz.SafeClose(apiSrv, &retErr)

		kasConn = realKASConn
		apiServer = apiSrv.server
		registerKASAPI = func(desc *grpc.ServiceDesc) {}
		apiServerStart = apiSrv.Start
		privateAPIServerStart = func(stage stager.Stage) {}
		tunnelFactory = &agentk2kas_tunnel_agent.Factory{
			APIServerConn: apiSrv.inMemConn,
		}
	}
	// ========= things that depend on the mode of operation of the reverse tunnel: kas->agentk / agentk->kas :: END

	// Construct agent modules
	beforeServersModules, afterServersModules, err := a.constructModules(apiServer, registerKASAPI, kasConn,
		tunnelFactory, k8sFactory, lr, ot.reg, v, podID)
	if err != nil {
		return err
	}
	runner := a.newModuleRunner(kasConn)
	beforeServersModulesRun := runner.RegisterModules(beforeServersModules)
	afterServersModulesRun := runner.RegisterModules(afterServersModules)

	// Start events processing pipeline.
	loggingWatch := eventBroadcaster.StartStructuredLogging(0)
	defer loggingWatch.Stop()
	eventBroadcaster.StartRecordingToSink(&client_core_v1.EventSinkImpl{Interface: kubeClient.CoreV1().Events("")})
	defer eventBroadcaster.Shutdown()

	// Start things up. Stages are shut down in reverse order.
	return stager.RunStages(ctx,
		func(stage stager.Stage) {
			stage.Go(func(ctx context.Context) error {
				// Start leader runner.
				lr.Run(ctx)
				return nil
			})
		},
		func(stage stager.Stage) {
			// Start modules.
			stage.Go(beforeServersModulesRun)
			if runQuerier != nil {
				// Start querier. Tunnel routing depends on it so it should stop after servers.
				stage.Go(runQuerier)
			}
		},
		func(stage stager.Stage) {
			// Start servers.
			privateAPIServerStart(stage)
			apiServerStart(stage)
		},
		func(stage stager.Stage) {
			// Start modules that use the API server.
			stage.Go(afterServersModulesRun)
		},
		func(stage stager.Stage) {
			// Start configuration refresh.
			stage.Go(runner.RunConfigurationRefresh)
		},
	)
}

func (a *App) newRPCAPIFactory() modshared.RPCAPIFactory {
	return func(ctx context.Context, method string) modshared.RPCAPI {
		service, method := grpctool.SplitGRPCMethod(method)
		return &agentRPCAPI{
			RPCAPIStub: modshared.RPCAPIStub{
				Logger:    a.Log.With(logz.TraceIDFromContext(ctx), logz.GRPCService(service), logz.GRPCMethod(method)),
				StreamCtx: ctx,
			},
		}
	}
}

func (a *App) newModuleRunner(kasConn grpc.ClientConnInterface) *moduleRunner {
	return &moduleRunner{
		log: a.Log,
		configurationWatcher: &agent_configuration_rpc.ConfigurationWatcher{
			Log:    a.Log,
			Client: agent_configuration_rpc.NewAgentConfigurationClient(kasConn),
			PollConfig: retry.NewPollConfigFactory(0, retry.NewExponentialBackoffFactory(
				getConfigurationInitBackoff,
				getConfigurationMaxBackoff,
				getConfigurationResetDuration,
				getConfigurationBackoffFactor,
				getConfigurationJitter,
			)),
			ConfigPreProcessor: func(data agent_configuration_rpc.ConfigurationData) error {
				err := a.AgentID.Set(data.Config.AgentId)
				if err != nil {
					return err
				}
				u, err := url.Parse(data.Config.GitlabExternalUrl)
				if err != nil {
					return fmt.Errorf("unable to parse configured GitLab External URL %q: %w", data.Config.GitlabExternalUrl, err)
				}
				return a.GitLabExternalURL.Set(*u)
			},
		},
	}
}

func (a *App) constructModules(apiServer grpctool.GRPCServer, registerKASAPI func(*grpc.ServiceDesc),
	kasConn grpc.ClientConnInterface, tunnelFactory modagent.Factory, k8sFactory util.Factory, lr *leaderRunner,
	reg *prometheus.Registry, v prototool.Validator, podID int64) ([]modagent.Module, []modagent.Module, error) {
	accessClient := gitlab_access_rpc.NewGitlabAccessClient(kasConn)
	factories := []modagent.Factory{
		&agent_configuration_agent.Factory{},
		&agent_registrar_agent.Factory{PodID: podID},
		&flux_agent.Factory{},
		&gitlab_access_agent.Factory{},
		&google_profiler_agent.Factory{},
		&kubernetes_api_agent.Factory{},
		&manifestops.Factory{},
		&observability_agent.Factory{
			LogLevel:            a.LogLevel,
			GRPCLogLevel:        a.GRPCLogLevel,
			DefaultGRPCLogLevel: defaultGRPCLogLevel,
			Gatherer:            reg,
			Registerer:          reg,
			ListenNetwork:       a.ObservabilityListenNetwork,
			ListenAddress:       a.ObservabilityListenAddress,
			CertFile:            a.ObservabilityCertFile,
			KeyFile:             a.ObservabilityKeyFile,
		},
		&remote_development_agent.Factory{},
		&starboard_vulnerability.Factory{},
		tunnelFactory,
	}
	var beforeServersModules, afterServersModules []modagent.Module
	for _, f := range factories {
		moduleName := f.Name()
		moduleLog := a.Log.With(logz.ModuleName(moduleName))
		module, err := f.New(&modagent.Config{
			Log:       moduleLog,
			AgentMeta: a.AgentMeta,
			API: &agentAPI{
				moduleName:        moduleName,
				agentID:           a.AgentID,
				gitLabExternalURL: a.GitLabExternalURL,
				client:            accessClient,
			},
			K8sUtilFactory:     k8sFactory,
			KASConn:            kasConn,
			APIServer:          apiServer,
			RegisterKASAPI:     registerKASAPI,
			AgentName:          agentName,
			ServiceAccountName: a.ServiceAccountName,
			Validator:          v,
		})
		if err != nil {
			return nil, nil, err
		}
		if module == nil {
			moduleLog.Debug("Module is not started, because the factory did not create it")
			continue
		}
		if f.IsProducingLeaderModules() {
			module = lr.WrapModule(module)
		}
		phase := f.StartStopPhase()
		switch phase {
		case modshared.ModuleStartBeforeServers:
			beforeServersModules = append(beforeServersModules, module)
		case modshared.ModuleStartAfterServers:
			afterServersModules = append(afterServersModules, module)
		default:
			return nil, nil, fmt.Errorf("invalid StartStopPhase from factory %s: %d", moduleName, phase)
		}
	}
	return beforeServersModules, afterServersModules, nil
}

func (a *App) constructKASConnection(ot *obsTools, v prototool.Validator) (*grpc.ClientConn, error) {
	tlsConfig, err := tlstool.ClientConfigWithCACert(a.KASCACertFile)
	if err != nil {
		return nil, err
	}
	tlsConfig.InsecureSkipVerify = a.KASSkipTLSVerify
	tlsConfig.ServerName = a.KASTLSServerName
	u, err := url.Parse(a.KASAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid gitlab-kas address: %w", err)
	}
	kasHeaders, err := parseHeaders(a.KASHeaders)
	if err != nil {
		return nil, err
	}
	userAgent := a.agentkName()
	opts := []grpc.DialOption{
		grpc.WithStatsHandler(otelgrpc.NewClientHandler(
			otelgrpc.WithTracerProvider(ot.tp),
			otelgrpc.WithMeterProvider(ot.mp),
			otelgrpc.WithPropagators(ot.p),
			otelgrpc.WithMessageEvents(otelgrpc.ReceivedEvents, otelgrpc.SentEvents),
		)),
		// Default gRPC parameters are good, no need to change them at the moment.
		// Specify them explicitly for discoverability.
		// See https://github.com/grpc/grpc/blob/master/doc/connection-backoff.md.
		grpc.WithConnectParams(grpc.ConnectParams{
			Backoff:           backoff.DefaultConfig,
			MinConnectTimeout: 20 * time.Second, // matches the default gRPC value.
		}),
		grpc.WithSharedWriteBuffer(true),
		grpc.WithDefaultCallOptions(grpc.UseCompressor(gzip.Name), grpc.MaxCallRecvMsgSize(api.GRPCMaxMessageSize)),
		grpc.WithUserAgent(userAgent),
		// keepalive.ClientParameters must be specified at least as large as what is allowed by the
		// server-side grpc.KeepaliveEnforcementPolicy
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			// kas allows min 20 seconds, trying to stay below 60 seconds (typical load-balancer timeout) and
			// above kas' server keepalive Time so that kas pings the client sometimes. This helps mitigate
			// reverse-proxies' enforced server response timeout.
			Time:                55 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.WithChainStreamInterceptor(
			ot.streamClientProm,
			grpctool.StreamClientValidatingInterceptor(v),
		),
		grpc.WithChainUnaryInterceptor(
			ot.unaryClientProm,
			grpctool.UnaryClientValidatingInterceptor(v),
		),
	}
	var addressToDial string
	// "grpcs" is the only scheme where encryption is done by gRPC.
	// "wss" is secure too but gRPC cannot know that, so we tell it it's not.
	secure := u.Scheme == "grpcs"
	switch u.Scheme {
	case "ws", "wss":
		addressToDial = "passthrough:" + a.KASAddress
		dialer := net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}
		kasHeaders.Set(httpz.UserAgentHeader, userAgent)
		kasHeaders.Set(httpz.AuthorizationHeader, "Bearer "+string(a.AgentToken))

		opts = append(opts, grpc.WithContextDialer(wstunnel.DialerForGRPC(api.WebSocketMaxMessageSize, &websocket.DialOptions{
			HTTPClient: &http.Client{
				Transport: &http.Transport{
					Proxy:                 http.ProxyFromEnvironment,
					DialContext:           dialer.DialContext,
					TLSClientConfig:       tlsConfig,
					MaxIdleConns:          10,
					IdleConnTimeout:       90 * time.Second,
					TLSHandshakeTimeout:   10 * time.Second,
					ResponseHeaderTimeout: 20 * time.Second,
				},
				CheckRedirect: func(req *http.Request, via []*http.Request) error {
					return http.ErrUseLastResponse
				},
			},
			HTTPHeader:      kasHeaders,
			CompressionMode: websocket.CompressionDisabled,
		})))
	case "grpc":
		// See https://github.com/grpc/grpc/blob/master/doc/naming.md.
		addressToDial = "dns:" + grpctool.HostWithPort(u)
		opts = append(opts,
			grpc.WithPerRPCCredentials(grpctool.NewHeaderMetadata(kasHeaders, !secure)),
			// See https://github.com/grpc/grpc/blob/master/doc/service_config.md.
			// See https://github.com/grpc/grpc/blob/master/doc/load-balancing.md.
			grpc.WithDefaultServiceConfig(`{"loadBalancingConfig":[{"round_robin":{}}]}`),
		)
	case "grpcs":
		// See https://github.com/grpc/grpc/blob/master/doc/naming.md.
		addressToDial = "dns:" + grpctool.HostWithPort(u)
		opts = append(opts,
			grpc.WithTransportCredentials(credentials.NewTLS(tlsConfig)),
			grpc.WithPerRPCCredentials(grpctool.NewHeaderMetadata(kasHeaders, !secure)),
			// See https://github.com/grpc/grpc/blob/master/doc/service_config.md.
			// See https://github.com/grpc/grpc/blob/master/doc/load-balancing.md.
			grpc.WithDefaultServiceConfig(`{"loadBalancingConfig":[{"round_robin":{}}]}`),
		)
	default:
		return nil, fmt.Errorf("unsupported scheme in GitLab Kubernetes Agent Server address: %q", u.Scheme)
	}
	if !secure {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}
	opts = append(opts, grpc.WithPerRPCCredentials(grpctool.NewTokenCredentials(a.AgentToken, !secure)))
	conn, err := grpc.NewClient(addressToDial, opts...)
	if err != nil {
		return nil, fmt.Errorf("gRPC.dial: %w", err)
	}
	return conn, nil
}

func (a *App) constructObservabilityTools() (ot *obsTools, stop func() error, retErr error) {
	// Metrics
	reg := prometheus.NewPedanticRegistry()
	goCollector := collectors.NewGoCollector()
	procCollector := collectors.NewProcessCollector(collectors.ProcessCollectorOpts{})
	srvProm := grpc_prometheus.NewServerMetrics()
	clientProm := grpc_prometheus.NewClientMetrics()
	err := metric.Register(reg, goCollector, procCollector, srvProm, clientProm)
	if err != nil {
		return nil, nil, err
	}
	streamProm := srvProm.StreamServerInterceptor()
	unaryProm := srvProm.UnaryServerInterceptor()
	streamClientProm := clientProm.StreamClientInterceptor()
	unaryClientProm := clientProm.UnaryClientInterceptor()

	// TODO Tracing
	tp := noop.NewTracerProvider()
	p := propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{})

	// TODO metrics via OTEL
	mp := metricnoop.NewMeterProvider()

	return &obsTools{
			reg:              reg,
			tp:               tp,
			mp:               mp,
			p:                p,
			streamProm:       streamProm,
			unaryProm:        unaryProm,
			streamClientProm: streamClientProm,
			unaryClientProm:  unaryClientProm,
		}, func() error {
			return nil
		}, nil
}

// agentkName return a string to use as User-Agent or Server HTTP header.
func (a *App) agentkName() string {
	return fmt.Sprintf("%s/%s/%s", agentName, a.AgentMeta.Version, a.AgentMeta.GitRef)
}

func NewCommand() *cobra.Command {
	kubeConfigFlags := genericclioptions.NewConfigFlags(true)
	a := App{
		AgentMeta: &entity.AgentMeta{
			Version:           cmd.Version,
			CommitId:          cmd.GitRef, // For backwards compatibility.
			GitRef:            cmd.GitRef,
			KubernetesVersion: &entity.KubernetesVersion{},
		},
		AgentID:            syncz.NewValueHolder[int64](),
		GitLabExternalURL:  syncz.NewValueHolder[url.URL](),
		ServiceAccountName: os.Getenv(envVarServiceAccountName),
		K8sClientGetter:    kubeConfigFlags,
	}
	c := &cobra.Command{
		Use:   "agentk",
		Short: "GitLab Agent for Kubernetes",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) (retErr error) {
			podNs := os.Getenv(envVarPodNamespace)
			if podNs == "" {
				return fmt.Errorf("%s environment variable is required but is empty", envVarPodNamespace)
			}
			podName := os.Getenv(envVarPodName)
			if podName == "" {
				return fmt.Errorf("%s environment variable is required but is empty", envVarPodName)
			}

			tokenFromEnv, ok := os.LookupEnv(envVarAgentkToken)
			switch {
			case a.TokenFile != "" && ok:
				return fmt.Errorf("unable to use both token file and %s environment variable to set the agent token", envVarAgentkToken)
			case a.TokenFile != "":
				tokenData, err := os.ReadFile(a.TokenFile)
				if err != nil {
					return fmt.Errorf("token file: %w", err)
				}
				tokenData = bytes.TrimSuffix(tokenData, []byte{'\n'})
				a.AgentToken = api.AgentToken(tokenData)
			case ok:
				a.AgentToken = api.AgentToken(tokenFromEnv)
				err := os.Unsetenv(envVarAgentkToken)
				if err != nil {
					return fmt.Errorf("failed to unset env var: %w", err)
				}
			default:
				return fmt.Errorf("agent token not set. Please set either token file or %s environment variable", envVarAgentkToken)
			}

			a.AgentMeta.PodNamespace = podNs
			a.AgentMeta.PodName = podName
			stderr := &logz.LockedWriter{Writer: os.Stderr}
			handler, logLevel, err := a.logHandler(envVarLogLevel, defaultLogLevel, stderr)
			if err != nil {
				return err
			}
			a.Log = slog.New(handler)
			a.LogLevel = logLevel

			grpcHandler, grpcLogLevel, err := a.logHandler(envVarGRPCLogLevel, defaultGRPCLogLevel, stderr)
			if err != nil {
				return err
			}
			a.GRPCLogLevel = grpcLogLevel

			grpclog.SetLoggerV2(&grpctool.Logger{Handler: grpcHandler}) // pipe gRPC logs into slog
			logrLogger := logr.FromSlogHandler(handler)
			// Kubernetes uses klog so here we pipe all logs from it to our logger via an adapter.
			klog.SetLogger(logrLogger)
			otel.SetLogger(logrLogger)
			otel.SetErrorHandler((*metric.OtelErrorHandler)(a.Log))

			return a.Run(cmd.Context())
		},
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	f := c.Flags()
	f.StringVar(&a.KASAddress, "kas-address", "", "GitLab Kubernetes Agent Server address")
	f.StringVar(&a.TokenFile, "token-file", "", "File with access token")

	f.StringVar(&a.KASCACertFile, "kas-ca-cert-file", "", "File with X.509 certificate authority certificate in PEM format. Used for verifying cert of KAS (GitLab Kubernetes Agent Server)")
	f.StringArrayVar(&a.KASHeaders, "kas-header", []string{}, "HTTP headers to set when connecting to the agent server")
	f.BoolVar(&a.KASSkipTLSVerify, "kas-insecure-skip-tls-verify", false, "If true, the agent server's certificate will not be checked for validity. This will make the connection insecure")
	f.StringVar(&a.KASTLSServerName, "kas-tls-server-name", "", "Server name to use for agent server certificate validation. If it is not provided, the hostname used to contact the server is used")

	f.StringVar(&a.APIListenNetwork, "api-listen-network", defaultAPIListenNetwork, "API network to listen on")
	f.StringVar(&a.APIListenAddress, "api-listen-address", "", "API address to listen on")
	f.StringVar(&a.APICertFile, "api-cert-file", "", "File with X.509 certificate in PEM format for API endpoint TLS")
	f.StringVar(&a.APIKeyFile, "api-key-file", "", "File with X.509 key in PEM format for API endpoint TLS")
	f.StringVar(&a.APIJWTFile, "api-jwt-file", "", "Base64-encoded EdDSA public key to validate JWT tokens from kas. Used for API endpoint")
	f.StringVar(&a.APICACertFile, "api-client-ca-cert-file", "", "File with X.509 certificate authority certificate in PEM format. Used for verifying client cert of KAS (GitLab Kubernetes Agent Server). This is used for kas->agentk mTLS")
	f.BoolVar(&a.APIMTLS, "api-mtls", false, "Used to enabled kas->agentk mTLS. Defaults to true when --api-client-ca-cert-file is specified")
	c.MarkFlagsRequiredTogether("api-cert-file", "api-key-file")
	c.MarkFlagsMutuallyExclusive("api-jwt-file", "api-client-ca-cert-file")

	f.StringVar(&a.PrivateAPIListenNetwork, "private-api-listen-network", defaultPrivateAPIListenNetwork, "Private API network to listen on")
	f.StringVar(&a.PrivateAPIListenAddress, "private-api-listen-address", defaultPrivateAPIListenAddress, "Private API address to listen on")
	f.StringVar(&a.PrivateAPICertFile, "private-api-cert-file", "", "File with X.509 certificate in PEM format for private API endpoint TLS")
	f.StringVar(&a.PrivateAPIKeyFile, "private-api-key-file", "", "File with X.509 key in PEM format for private API endpoint TLS")
	f.StringVar(&a.PrivateAPICACertFile, "private-api-ca-cert-file", "", "File with X.509 certificate authority certificate in PEM format for private API endpoint TLS")
	f.StringVar(&a.PrivateAPIJWTFile, "private-api-jwt-file", "", "Base64-encoded secret for JWT token creation and validation for agentk to agentk private API access")
	c.MarkFlagsRequiredTogether("private-api-cert-file", "private-api-key-file")

	f.StringVar(&a.ObservabilityListenNetwork, "observability-listen-network", defaultObservabilityListenNetwork, "Observability network to listen on")
	f.StringVar(&a.ObservabilityListenAddress, "observability-listen-address", defaultObservabilityListenAddress, "Observability address to listen on")
	f.StringVar(&a.ObservabilityCertFile, "observability-cert-file", "", "File with X.509 certificate in PEM format for observability endpoint TLS")
	f.StringVar(&a.ObservabilityKeyFile, "observability-key-file", "", "File with X.509 key in PEM format for observability endpoint TLS")
	c.MarkFlagsRequiredTogether("observability-cert-file", "observability-key-file")

	kubeConfigFlags.AddFlags(f)
	c.MarkFlagsOneRequired("kas-address", "api-listen-address")
	c.MarkFlagsMutuallyExclusive("kas-address", "api-listen-address")

	return c
}

func parseHeaders(raw []string) (http.Header, error) {
	header := http.Header{}
	for _, h := range raw {
		k, v, ok := strings.Cut(h, ":")
		if !ok {
			return nil, fmt.Errorf("invalid header supplied: %s", h)
		}
		k, v = strings.Trim(k, " "), strings.Trim(v, " ")
		if len(k) < 1 || len(v) < 1 {
			return nil, fmt.Errorf("invalid header supplied: %s", h)
		}
		header.Add(k, v)
	}
	return header, nil
}
