package engine

import "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/autoflow/flow"

func toFlowModuleSources(ms []*ModuleSource) []flow.ModuleSource {
	fms := make([]flow.ModuleSource, len(ms))
	for i, m := range ms {
		fms[i] = m.toFlowModuleSource()
	}
	return fms
}

func (x *ModuleSource) toFlowModuleSource() flow.ModuleSource {
	return flow.ModuleSource{
		SourceName: x.SourceName,
		File:       x.File,
		Data:       x.Data,
	}
}

func fromFlowModuleSources(fms []flow.ModuleSource) []*ModuleSource {
	ms := make([]*ModuleSource, len(fms))
	for i, m := range fms {
		ms[i] = fromFlowModuleSource(m)
	}
	return ms
}

func fromFlowModuleSource(fm flow.ModuleSource) *ModuleSource {
	return &ModuleSource{
		SourceName: fm.SourceName,
		File:       fm.File,
		Data:       fm.Data,
	}
}
