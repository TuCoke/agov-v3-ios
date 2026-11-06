package store

import (
	"context"
	"time"
)

// prepareSchema 先执行已发布迁移，再安装新增独立仓库；不修改历史迁移 SQL。
func (d *DB) prepareSchema() error {
	if err := d.migrate(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := d.initWorkflowVersions(ctx); err != nil {
		return err
	}
	if err := d.initInteractionAudit(ctx); err != nil {
		return err
	}
	if err := d.initKernelUpdates(ctx); err != nil {
		return err
	}
	// 全局目标内核版本 + 每台设备的内核状态(自动升级的依据)。
	if err := d.initKernelPolicy(ctx); err != nil {
		return err
	}
	if err := d.initMaterials(ctx); err != nil {
		return err
	}
	if err := d.initRuntimeLogs(ctx); err != nil {
		return err
	}
	if err := d.initDeviceHolds(ctx); err != nil {
		return err
	}
	if err := d.initDispatches(ctx); err != nil {
		return err
	}
	if err := d.initCredentials(ctx); err != nil {
		return err
	}
	if err := d.initResults(ctx); err != nil {
		return err
	}
	if err := d.initArtifacts(ctx); err != nil {
		return err
	}
	if err := d.initArtifactBlobs(ctx); err != nil {
		return err
	}
	if err := d.initWorkflowWaits(ctx); err != nil {
		return err
	}
	if err := d.initWorkflowCheckpoints(ctx); err != nil {
		return err
	}
	if err := d.initVerifications(ctx); err != nil {
		return err
	}
	if err := d.initVerificationJobs(ctx); err != nil {
		return err
	}
	return d.initSchedules(ctx)
}
