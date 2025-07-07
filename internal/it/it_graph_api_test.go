package it

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/testing/testhelpers"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/pkg/agentcfg"
	"google.golang.org/protobuf/encoding/protojson"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
)

func TestGraphAPIManual(t *testing.T) {
	t.SkipNow()

	const (
		kasKubernetesAPIURL = "http://gdk.test:8154/-/k8s-proxy"
		credential          = "Bearer pat:3:tL1uN9hQTcZgJ2yUpTKM" // Oh no a real GDK PAT!
	)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	conn, err := dialWS(ctx, kasKubernetesAPIURL+"/graph", credential, "gitlab-agent-graph-api")
	require.NoError(t, err)

	gw := graphWatcher{
		t:       t,
		conn:    conn,
		require: require.New(t),
		assert:  assert.New(t),
	}
	defer gw.Close()

	reqData, err := protojson.Marshal(&rpc.WatchGraphWebSocketRequest{
		Queries: []*rpc.Query{
			{
				Query: &rpc.Query_Include_{
					Include: &rpc.Query_Include{
						ResourceSelectorExpression: "group == '' && version == 'v1' && resource == 'pods'",
						Object: &rpc.Query_IncludeObject{
							ObjectSelectorExpression: "'k8s-app' in labels && labels['k8s-app'] == 'kube-dns'",
							JsonPath:                 "['metadata.name', 'metadata.namespace']",
						},
					},
				},
			},
		},
		Namespaces: &rpc.Namespaces{
			Names: []string{"kube-system"},
		},
	})
	require.NoError(t, err)

	err = conn.Write(ctx, websocket.MessageText, reqData)
	require.NoError(t, err)

	for {
		//ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		a := gw.NextAction(ctx)
		aBytes, err := json.Marshal(a)
		require.NoError(t, err)
		t.Log(string(aBytes))
		//cancel()
	}
}

func (s *integrationSuite) TestGraphAPI() {
	gitalySrv := s.startGitaly(gitalyOptions{})
	s.setupGitLabMocks(gitalySrv, true)
	s.setupGitalyMocksForAgentConfig(&agentcfg.ConfigurationFile{
		Observability: &agentcfg.ObservabilityCF{
			Logging: &agentcfg.LoggingCF{
				Level:     agentcfg.LogLevelEnum_debug,
				GrpcLevel: ptr.To(agentcfg.LogLevelEnum_debug),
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

	cmaps := s.k8s.CoreV1().ConfigMaps(s.ns)
	rbacRoles := s.k8s.RbacV1().Roles(s.ns)
	rbacRoleBindings := s.k8s.RbacV1().RoleBindings(s.ns)
	s.Run("create,delete,owner references,whole object,namespace by label", func() {
		gw := s.newGraphWatcher(kas, &rpc.WatchGraphWebSocketRequest{
			Queries: []*rpc.Query{
				{ // Want configmaps with a certain label, nothing else
					Query: &rpc.Query_Include_{
						Include: &rpc.Query_Include{
							ResourceSelectorExpression: "group == '' && version == 'v1' && resource == 'configmaps'",
							Object: &rpc.Query_IncludeObject{
								LabelSelector: "ls=test1",
							},
						},
					},
				},
			},
			Namespaces: &rpc.Namespaces{
				LabelSelector: "ls=" + nsLabel, // want them in any namespace with this label
			},
		})
		defer gw.Close()
		expectedG := newObjectGraph()

		// 1. Setup ConfigMap 1
		cm1 := &corev1.ConfigMap{
			TypeMeta: metav1.TypeMeta{
				Kind:       "ConfigMap",
				APIVersion: "v1",
			},
			ObjectMeta: metav1.ObjectMeta{
				Name:      "cm1",
				Namespace: s.ns,
				Labels: map[string]string{
					"ls": "test1",
				},
				OwnerReferences: []metav1.OwnerReference{ // this owner reference is ignored since we are not watching namespaces.
					{
						APIVersion: "v1",
						Kind:       "Namespace",
						Name:       s.ns,
						UID:        s.nsObj.UID,
						Controller: ptr.To(true),
					},
				},
			},
		}
		cm1Obj, err := cmaps.Create(s.ctx, cm1, metav1.CreateOptions{})
		s.Require().NoError(err)

		cm1Unstr := s.toUnstructured(cm1, cm1Obj)
		cm1Vx := vertex{
			Group:     "",
			Version:   "v1",
			Resource:  "configmaps",
			Namespace: cm1Obj.Namespace,
			Name:      cm1Obj.Name,
		}
		expectedG.SetVertex(cm1Vx, cm1Unstr, nil)
		gw.WatchUntil(s.ctx, s.isEqualGraph(expectedG))

		// 2. Setup ConfigMap 2
		cm2 := &corev1.ConfigMap{
			TypeMeta: metav1.TypeMeta{
				Kind:       "ConfigMap",
				APIVersion: "v1",
			},
			ObjectMeta: metav1.ObjectMeta{
				Name:      "cm2",
				Namespace: s.ns,
				Labels: map[string]string{
					"ls": "test1",
				},
				OwnerReferences: []metav1.OwnerReference{ // valid owner reference
					{
						APIVersion: "v1",
						Kind:       "ConfigMap",
						Name:       cm1Obj.Name,
						UID:        cm1Obj.UID,
					},
				},
			},
		}
		cm2Obj, err := cmaps.Create(s.ctx, cm2, metav1.CreateOptions{})
		s.Require().NoError(err)
		cm2Unstr := s.toUnstructured(cm2, cm2Obj)
		cm2Vx := vertex{
			Group:     "",
			Version:   "v1",
			Resource:  "configmaps",
			Namespace: cm2Obj.Namespace,
			Name:      cm2Obj.Name,
		}
		expectedG.SetVertex(cm2Vx, cm2Unstr, nil)
		expectedG.SetArc(cm2Vx, cm1Vx, "or", nil)
		gw.WatchUntil(s.ctx, s.isEqualGraph(expectedG))

		// 3. Delete ConfigMap 2
		expectedG.DeleteVertexAndArcs(cm2Vx)
		err = cmaps.Delete(s.ctx, cm2Obj.Name, metav1.DeleteOptions{})
		s.Require().NoError(err)
		gw.WatchUntil(s.ctx, s.isEqualGraph(expectedG))

		// 4. Delete ConfigMap 1
		expectedG.DeleteVertex(cm1Vx)
		err = cmaps.Delete(s.ctx, cm1Obj.Name, metav1.DeleteOptions{})
		s.Require().NoError(err)
		gw.WatchUntil(s.ctx, s.isEqualGraph(expectedG))
	})
	s.Run("owner references", func() {
		gw := s.newGraphWatcher(kas, &rpc.WatchGraphWebSocketRequest{
			Queries: []*rpc.Query{
				{ // Want configmaps with a certain label, nothing else
					Query: &rpc.Query_Include_{
						Include: &rpc.Query_Include{
							ResourceSelectorExpression: "group == 'rbac.authorization.k8s.io' && version == 'v1' && resource in ['roles', 'rolebindings']",
						},
					},
				},
			},
			Namespaces: &rpc.Namespaces{
				LabelSelector: "ls=" + nsLabel, // want them in any namespace with this label
			},
		})
		defer gw.Close()
		expectedG := newObjectGraph()

		r1 := &rbacv1.Role{
			TypeMeta: metav1.TypeMeta{
				Kind:       "Role",
				APIVersion: "rbac.authorization.k8s.io/v1",
			},
			ObjectMeta: metav1.ObjectMeta{
				Name:      "role1",
				Namespace: s.ns,
			},
		}
		rb1 := &rbacv1.RoleBinding{
			TypeMeta: metav1.TypeMeta{
				Kind:       "RoleBinding",
				APIVersion: "rbac.authorization.k8s.io/v1",
			},
			ObjectMeta: metav1.ObjectMeta{
				Name:      "rb1",
				Namespace: s.ns,
			},
			RoleRef: rbacv1.RoleRef{
				APIGroup: "rbac.authorization.k8s.io",
				Kind:     "Role",
				Name:     r1.Name,
			},
		}
		// 1. Create a RoleBinding that refs a Role that does not exist.
		rb1obj, err := rbacRoleBindings.Create(s.ctx, rb1, metav1.CreateOptions{})
		s.Require().NoError(err)
		rb1Unstr := s.toUnstructured(rb1, rb1obj)
		rb1Vx := vertex{
			Group:     "rbac.authorization.k8s.io",
			Version:   "v1",
			Resource:  "rolebindings",
			Namespace: rb1obj.Namespace,
			Name:      rb1obj.Name,
		}
		r1Vx := vertex{
			Group:     "rbac.authorization.k8s.io",
			Version:   "v1",
			Resource:  "roles",
			Namespace: r1.Namespace,
			Name:      r1.Name,
		}
		expectedG.SetVertex(rb1Vx, rb1Unstr, nil)
		expectedG.SetArc(rb1Vx, r1Vx, "r", arcAttrs{
			"e": true,
		})
		gw.WatchUntil(s.ctx, s.isEqualGraph(expectedG))

		// 2. Create the Role that is referenced by the RoleBinding.
		r1obj, err := rbacRoles.Create(s.ctx, r1, metav1.CreateOptions{})
		s.Require().NoError(err)
		r1Unstr := s.toUnstructured(r1, r1obj)
		expectedG.SetArc(rb1Vx, r1Vx, "r", nil)
		expectedG.SetVertex(r1Vx, r1Unstr, nil)

		gw.WatchUntil(s.ctx, s.isEqualGraph(expectedG))

		// 3. Delete the Role again.
		err = rbacRoles.Delete(s.ctx, r1.Name, metav1.DeleteOptions{})
		s.Require().NoError(err)

		expectedG.DeleteVertex(r1Vx)
		expectedG.SetArc(rb1Vx, r1Vx, "r", arcAttrs{
			"e": true,
		})
		gw.WatchUntil(s.ctx, s.isEqualGraph(expectedG))
	})

	s.Run("create,JSON path,namespace by name", func() {
		gw := s.newGraphWatcher(kas, &rpc.WatchGraphWebSocketRequest{
			Queries: []*rpc.Query{
				{ // Want configmaps with a certain label, nothing else
					Query: &rpc.Query_Include_{
						Include: &rpc.Query_Include{
							ResourceSelectorExpression: "group == '' && version == 'v1' && resource == 'configmaps'",
							Object: &rpc.Query_IncludeObject{
								LabelSelector: "ls=test2",
								JsonPath:      "['metadata.name', 'metadata.namespace']", // only want these fields
							},
						},
					},
				},
			},
			Namespaces: &rpc.Namespaces{
				Names: []string{s.ns}, // only this namespace
			},
		})
		defer gw.Close()
		expectedG := newObjectGraph()

		cm1 := &corev1.ConfigMap{
			TypeMeta: metav1.TypeMeta{
				Kind:       "ConfigMap",
				APIVersion: "v1",
			},
			ObjectMeta: metav1.ObjectMeta{
				Name:      "cm1",
				Namespace: s.ns,
				Labels: map[string]string{
					"ls": "test2",
				},
			},
		}
		cm1Obj, err := cmaps.Create(s.ctx, cm1, metav1.CreateOptions{})
		s.Require().NoError(err)
		cm1Vx := vertex{
			Group:     "",
			Version:   "v1",
			Resource:  "configmaps",
			Namespace: cm1Obj.Namespace,
			Name:      cm1Obj.Name,
		}
		expectedG.SetVertex(cm1Vx, nil, []any{cm1Obj.Name, cm1Obj.Namespace})
		gw.WatchUntil(s.ctx, s.isEqualGraph(expectedG))
	})
}

func (s *integrationSuite) newGraphWatcher(kas *kasHolder, req *rpc.WatchGraphWebSocketRequest) *graphWatcher {
	reqData, err := protojson.Marshal(req)
	s.Require().NoError(err)

	conn := s.dialWS(kas, testhelpers.AgentkKey1)

	err = conn.Write(s.ctx, websocket.MessageText, reqData)
	if err != nil {
		_ = conn.CloseNow()
	}
	s.Require().NoError(err)

	return &graphWatcher{
		t:       s.T(),
		conn:    conn,
		require: s.Require(),
		assert:  s.Assert(),
		graph:   newObjectGraph(),
	}
}

func (s *integrationSuite) toUnstructured(src, o runtime.Object) map[string]any {
	ou, err := runtime.DefaultUnstructuredConverter.ToUnstructured(o)
	s.Require().NoError(err)

	// Copy GVK
	u := unstructured.Unstructured{Object: ou}
	gvk := src.GetObjectKind().GroupVersionKind()
	u.SetKind(gvk.Kind)
	u.SetAPIVersion(gvk.GroupVersion().String())

	return ou
}

func (s *integrationSuite) isEqualGraph(expectedG *objectGraph) func(*objectGraph) bool {
	return func(g *objectGraph) bool {
		d := cmp.Diff(expectedG, g)
		if d == "" {
			return true
		}
		s.T().Log(d)
		return false
	}
}

type graphWatcher struct {
	t       *testing.T
	conn    *websocket.Conn
	require *require.Assertions
	assert  *assert.Assertions
	graph   *objectGraph
	resp    jsonWatchGraphResponse
}

func (w *graphWatcher) Close() {
	err := w.conn.Close(websocket.StatusNormalClosure, "")
	w.assert.NoError(err)
}

func (w *graphWatcher) WatchUntil(ctx context.Context, f func(*objectGraph) bool) {
	for {
		a := w.NextAction(ctx)
		w.applyAction(a)
		if f(w.graph) {
			return
		}
	}
}

func (w *graphWatcher) NextAction(ctx context.Context) jsonWatchGraphAction {
	for {
		if len(w.resp.Actions) > 0 {
			a := w.resp.Actions[0]
			w.resp.Actions = w.resp.Actions[1:]
			return a
		}
		_, msg, err := w.conn.Read(ctx)
		w.require.NoError(err)

		err = json.Unmarshal(msg, &w.resp)
		w.require.NoError(err)
		for _, warn := range w.resp.Warnings {
			warnData, err := json.Marshal(warn)
			w.require.NoError(err)
			w.t.Log(string(warnData))
		}
	}
}

func (w *graphWatcher) applyAction(a jsonWatchGraphAction) {
	switch {
	case a.SetVertex != nil:
		sv := a.SetVertex
		w.t.Log("SetVertex", sv.Vertex)
		w.graph.SetVertex(sv.Vertex, sv.Object, sv.JSONPath)
	case a.SetArc != nil:
		sa := a.SetArc
		w.t.Log("SetArc", sa.Source, "->", sa.Destination, sa.Type)
		w.graph.SetArc(sa.Source, sa.Destination, sa.Type, sa.Attributes)
	case a.DeleteVertex != nil:
		dv := a.DeleteVertex
		w.t.Log("DeleteVertex", dv.Vertex)
		w.graph.DeleteVertex(dv.Vertex)
	case a.DeleteArc != nil:
		da := a.DeleteArc
		w.t.Log("DeleteArc", da.Source, "->", da.Destination, da.Type)
		w.graph.DeleteArc(da.Source, da.Destination, da.Type)
	default:
		w.t.Fatalf("unknown action: %T", a)
	}
}

type jsonWatchGraphResponse struct {
	Actions  []jsonWatchGraphAction  `json:"actions,omitempty"`
	Warnings []jsonWatchGraphWarning `json:"warnings,omitempty"`
}

type jsonWatchGraphAction struct {
	SetVertex    *jsonSetVertex    `json:"svx,omitempty"`
	DeleteVertex *jsonDeleteVertex `json:"dvx,omitempty"`
	SetArc       *jsonSetArc       `json:"sarc,omitempty"`
	DeleteArc    *jsonDeleteArc    `json:"darc,omitempty"`
}

type vertex struct {
	Group     string `json:"g,omitempty"`
	Version   string `json:"v"`
	Resource  string `json:"r"`
	Namespace string `json:"ns,omitempty"`
	Name      string `json:"n"`
}

func (v vertex) String() string {
	return fmt.Sprintf("%s/%s/%s ns=%s n=%s", v.Group, v.Version, v.Resource, v.Namespace, v.Name)
}

type vertexData struct {
	Object   map[string]any
	JSONPath []any
}

type jsonSetVertex struct {
	Vertex   vertex         `json:"vx"`
	Object   map[string]any `json:"o,omitempty"`
	JSONPath []any          `json:"j,omitempty"`
}

type jsonDeleteVertex struct {
	Vertex vertex `json:"vx"`
}

type arcType string

// arcAttrs is the arc's attributes.
// We use a map rather than a struct to make sure we catch all fields that are emitted by the server.
// That way the tests will catch any changes in the server behavior.
type arcAttrs map[string]any

type Arc struct {
	Source      vertex  `json:"s"`
	Destination vertex  `json:"d"`
	Type        arcType `json:"t"`
}

type jsonSetArc struct {
	Arc
	Attributes arcAttrs `json:"a,omitempty"`
}

type jsonDeleteArc struct {
	Arc
}

type jsonWatchGraphWarning struct {
	Type       string         `json:"t"`
	Message    string         `json:"m"`
	Attributes map[string]any `json:"a,omitempty"`
}

type arcToVertex struct {
	To      vertex
	ArcType arcType
}

type objectGraph struct {
	ID2vertex map[vertex]vertexData
	ID2arcSet map[vertex]map[arcToVertex]arcAttrs
}

func newObjectGraph() *objectGraph {
	return &objectGraph{
		ID2vertex: make(map[vertex]vertexData),
		ID2arcSet: make(map[vertex]map[arcToVertex]arcAttrs),
	}
}

func (g *objectGraph) SetVertex(vertex vertex, object map[string]any, jsonPath []any) {
	g.ID2vertex[vertex] = vertexData{
		Object:   object,
		JSONPath: jsonPath,
	}
}

func (g *objectGraph) SetArc(source, destination vertex, arcType arcType, attributes arcAttrs) {
	if _, ok := g.ID2vertex[source]; !ok {
		panic(fmt.Sprintf("source vertex %s not found in graph", source))
	}
	arcSet := g.ID2arcSet[source]
	if arcSet == nil {
		arcSet = make(map[arcToVertex]arcAttrs)
		g.ID2arcSet[source] = arcSet
	}
	toV := arcToVertex{
		To:      destination,
		ArcType: arcType,
	}
	arcSet[toV] = attributes
}

func (g *objectGraph) deleteVertexInternal(vertex vertex) {
	if _, ok := g.ID2vertex[vertex]; !ok {
		panic(fmt.Sprintf("vertex %s not found in graph", vertex))
	}
	delete(g.ID2vertex, vertex)
}

func (g *objectGraph) DeleteVertex(vertex vertex) {
	g.deleteVertexInternal(vertex)
	if arcSet, ok := g.ID2arcSet[vertex]; ok {
		panic(fmt.Sprintf("still have arcs, but not expected to have them for %s: %v", vertex, arcSet))
	}
}

func (g *objectGraph) DeleteVertexAndArcs(vertex vertex) {
	g.deleteVertexInternal(vertex)
	delete(g.ID2arcSet, vertex)
}

func (g *objectGraph) DeleteArc(source, destination vertex, arcType arcType) {
	arcSet := g.ID2arcSet[source]
	toV := arcToVertex{
		To:      destination,
		ArcType: arcType,
	}
	delete(arcSet, toV)
	if len(arcSet) == 0 {
		delete(g.ID2arcSet, source)
	}
}
