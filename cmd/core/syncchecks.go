package main

import (
	"context"
	"fmt"

	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	viewskube "github.com/arkadiuss/openfief/internal/views/kube"
)

// syncChecks are the attention checks of the connectors' syncs (D-196) in
// syncs: those that keep failing, and the prices they miss (D-130). In a
// cluster they are about the installed plugins alone, so what is open about
// an uninstalled one clears. Outside one, where installed is nil, nothing
// says which plugins there are, and they are about every instance on record.
func syncChecks(syncs attentionapp.Syncs, installed *viewskube.Plugins) []attentionapp.Check {
	if installed != nil {
		syncs = syncsOf(syncs, installed)
	}
	return []attentionapp.Check{attentionapp.FailingSyncs(syncs), attentionapp.MissingPrices(syncs)}
}

// syncsOf returns the statuses in syncs of the plugins installed lists.
func syncsOf(syncs attentionapp.Syncs, installed installedPlugins) attentionapp.InstalledSyncs {
	return attentionapp.InstalledSyncs{Syncs: syncs, Installed: func(ctx context.Context) ([]string, error) {
		records, err := installed.InstalledPlugins(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing the installed plugins: %w", err)
		}
		names := make([]string, 0, len(records))
		for i := range records {
			names = append(names, records[i].Instance)
		}
		return names, nil
	}}
}
