package docsregistry

type Origin string

const (
	OriginUpstream Origin = "upstream"
	OriginSite     Origin = "site"
)

type Page struct {
	Group      string
	Title      string
	SourcePath string
	PublicPath string
	Origin     Origin
}

type Alias struct {
	PublicPath    string
	CanonicalPath string
}

type Tombstone struct {
	PublicPath string
}

type ChangeKind string

const (
	ChangeAdded          ChangeKind = "added"
	ChangeDeleted        ChangeKind = "deleted"
	ChangeProbableRename ChangeKind = "probable-rename"
)

type Resolution string

const (
	ResolutionPublished   Resolution = "published"
	ResolutionUnpublished Resolution = "unpublished"
	ResolutionStable      Resolution = "stable"
	ResolutionAlias       Resolution = "alias"
	ResolutionTombstone   Resolution = "tombstone"
)

type InventoryDecision struct {
	FromCommit    string
	ToCommit      string
	Kind          ChangeKind
	PreviousPath  string
	CurrentPath   string
	Resolution    Resolution
	PublicPath    string
	CanonicalPath string
}

type Registry struct {
	Pages      []Page
	Aliases    []Alias
	Tombstones []Tombstone
	Inventory  []InventoryDecision
}

var Current = Registry{
	Pages: []Page{
		{"Get started", "Cloud onboarding", "cloud-onboarding.md", "/docs/cloud-onboarding", OriginUpstream},
		{"Get started", "Self-hosted Hub operations", "hub-self-hosting.md", "/docs/hub-self-hosting", OriginUpstream},
		{"Get started", "Sprite runners", "sprite-runners.md", "/docs/sprite-runners", OriginUpstream},
		{"Get started", "Hosted capacity allowances", "hosted-allowances.md", "/docs/hosted-allowances", OriginUpstream},
		{"Get started", "API & MCP setup", "api-mcp-setup.md", "/docs/api-mcp-setup", OriginUpstream},
		{"Get started", "Project delivery", "project-delivery.md", "/docs/project-delivery", OriginUpstream},
		{"Get started", "Local board migration", "hub-local-migration.md", "/docs/hub-local-migration", OriginUpstream},
		{"Get started", "Configuration", "config.md", "/docs/configuration", OriginUpstream},
		{"Operate Detent", "Concepts", "concepts.md", "/docs/concepts", OriginUpstream},
		{"Operate Detent", "Dependency workflows", "dependency-workflows.md", "/docs/dependency-workflows", OriginUpstream},
		{"Operate Detent", "Admission criteria", "admission.md", "/docs/admission", OriginUpstream},
		{"Operate Detent", "Runner capacity", "runner-capacity.md", "/docs/runner-capacity", OriginUpstream},
		{"Operate Detent", "Runner usage", "runner-usage.md", "/docs/runner-usage", OriginUpstream},
		{"Operate Detent", "Runner telemetry and APIs", "dashboard-api.md", "/docs/dashboard-api", OriginUpstream},
		{"Operate Detent", "Operations report", "operations.md", "/docs/operations", OriginUpstream},
		{"Operate Detent", "Native review", "native-review.md", "/docs/native-review", OriginUpstream},
		{"Operate Detent", "MCP capabilities", "mcp-capabilities.md", "/docs/mcp-capabilities", OriginUpstream},
		{"Operate Detent", "Hub API", "hub-api.md", "/docs/hub-api", OriginUpstream},
		{"Operate Detent", "Diagnosis", "diagnosis.md", "/docs/diagnosis", OriginUpstream},
		{"Operate Detent", "Webhook freshness", "webhook-freshness.md", "/docs/webhook-freshness", OriginUpstream},
		{"detent.build guides", "Project contracts", "project-contracts.md", "/docs/site/project-contracts", OriginSite},
		{"detent.build guides", "The working-checkout merge-gate trap", "working-checkout-merge-gate.md", "/docs/site/working-checkout-merge-gate", OriginSite},
		{"Reference and contribute", "CLI reference", "cli.md", "/docs/cli", OriginUpstream},
		{"Reference and contribute", "Antigravity backend", "antigravity.md", "/docs/antigravity", OriginUpstream},
		{"Reference and contribute", "Local models", "local-models-ollama.md", "/docs/local-models", OriginUpstream},
		{"Reference and contribute", "Pi agent", "pi-agent.md", "/docs/pi-agent", OriginUpstream},
		{"Reference and contribute", "Multi-tenancy architecture", "architecture/multi-tenancy.md", "/docs/multi-tenancy", OriginUpstream},
	},
	Aliases: []Alias{
		{"/docs/getting-started", "/docs/cloud-onboarding"},
	},
	Tombstones: []Tombstone{
		{"/docs/project-onboarding"},
		{"/docs/bootstrap"},
		{"/docs/merge-train"},
		{"/docs/multi-project"},
		{"/docs/workflow-overlays"},
		{"/docs/scheduled-operations"},
		{"/docs/retrospection"},
		{"/docs/execution-seams"},
	},
	Inventory: []InventoryDecision{
		{FromCommit: release057, ToCommit: release164, Kind: ChangeProbableRename, PreviousPath: "getting-started.md", CurrentPath: "cloud-onboarding.md", Resolution: ResolutionAlias, PublicPath: "/docs/getting-started", CanonicalPath: "/docs/cloud-onboarding"},
		published("api-mcp-setup.md", "/docs/api-mcp-setup"),
		unpublishedAddition("artifact-access-contract.md"),
		unpublishedAddition("artifacts-deployment.md"),
		unpublishedAddition("branching.md"),
		unpublishedAddition("cloud-attachments.md"),
		unpublishedAddition("cloud-domain-migration.md"),
		unpublishedAddition("cloud-hub-rfc.md"),
		unpublishedAddition("cloud-pilot-evidence.md"),
		unpublishedAddition("cloud-workflow-migration.md"),
		unpublishedAddition("conversation/configuration-map.md"),
		unpublishedAddition("conversation/decisions.md"),
		unpublishedAddition("conversation/design-inventory.md"),
		unpublishedAddition("conversation/operations.md"),
		unpublishedAddition("deployment-mcp-fixtures.md"),
		unpublishedAddition("design-system/README.md"),
		unpublishedAddition("design-system/accessibility.md"),
		unpublishedAddition("design-system/brand.md"),
		unpublishedAddition("design-system/color-review.md"),
		unpublishedAddition("design-system/components.md"),
		unpublishedAddition("design-system/contributing.md"),
		unpublishedAddition("design-system/element-catalog.md"),
		unpublishedAddition("design-system/foundations.md"),
		unpublishedAddition("design-system/images/button.jpg"),
		unpublishedAddition("design-system/images/composer.jpg"),
		unpublishedAddition("design-system/images/conversation-timeline.jpg"),
		unpublishedAddition("design-system/images/foundations-type.jpg"),
		unpublishedAddition("design-system/images/gallery-overview-dark.jpg"),
		unpublishedAddition("design-system/images/gallery-overview-light.jpg"),
		unpublishedAddition("design-system/images/menu-open.jpg"),
		unpublishedAddition("design-system/images/sidebar-390.jpg"),
		unpublishedAddition("design-system/images/work-board.jpg"),
		unpublishedAddition("design-system/patterns.md"),
		unpublishedAddition("design-system/workpad.md"),
		published("diagnosis.md", "/docs/diagnosis"),
		unpublishedAddition("examples/artifacts/Caddyfile"),
		unpublishedAddition("examples/artifacts/detent-artifacts.service"),
		unpublishedAddition("examples/artifacts/service.json"),
		unpublishedAddition("examples/cloud/connection.conf"),
		unpublishedAddition("examples/cloud/nginx-check.conf"),
		unpublishedAddition("examples/cloud/production.conf"),
		unpublishedAddition("examples/cloud/staging.conf"),
		unpublishedAddition("examples/detent-cloud-migration-workflow.json"),
		unpublishedAddition("examples/hub/Caddyfile"),
		unpublishedAddition("examples/hub/README.md"),
		unpublishedAddition("examples/hub/com.digitaldrywood.detent.hub.plist"),
		unpublishedAddition("examples/hub/detent-hub.service"),
		unpublishedAddition("github-profiles.md"),
		published("hosted-allowances.md", "/docs/hosted-allowances"),
		unpublishedAddition("hosted-billing.md"),
		unpublishedAddition("hosted-identity.md"),
		published("hub-api.md", "/docs/hub-api"),
		published("hub-local-migration.md", "/docs/hub-local-migration"),
		published("hub-self-hosting.md", "/docs/hub-self-hosting"),
		unpublishedAddition("instruction-activity-audit.md"),
		unpublishedAddition("instruction-cost.md"),
		unpublishedAddition("invariants.md"),
		unpublishedAddition("local-board-migration.md"),
		published("mcp-capabilities.md", "/docs/mcp-capabilities"),
		unpublishedAddition("monthly-budgets.md"),
		unpublishedAddition("native-implementation-review-rollout.md"),
		unpublishedAddition("native-issue-archive.md"),
		published("native-review.md", "/docs/native-review"),
		published("operations.md", "/docs/operations"),
		published("pi-agent.md", "/docs/pi-agent"),
		published("project-delivery.md", "/docs/project-delivery"),
		published("runner-capacity.md", "/docs/runner-capacity"),
		published("runner-usage.md", "/docs/runner-usage"),
		unpublishedAddition("scheduled-cloud-diagnostics.md"),
		published("sprite-runners.md", "/docs/sprite-runners"),
		unpublishedAddition("sprite-usage.md"),
		unpublishedAddition("sprites-cloud-runners-spike.md"),
		unpublishedAddition("superpowers/specs/2026-09-11-merge-lane-operator-invariants-design.md"),
		unpublishedAddition("templates/blocked-handoff.md"),
		unpublishedAddition("templates/detent-orchestration-workflow.patch"),
		unpublishedAddition("templates/onboarding-legacy-paragraphs.md"),
		unpublishedAddition("test-suite-audit.md"),
		unpublishedAddition("validation/test-suite-audit/codex-review-keep.tsv"),
		unpublishedAddition("validation/test-suite-audit/codex-verify-25.tsv"),
		unpublishedAddition("validation/test-suite-audit/deleted.tsv"),
		unpublishedAddition("validation/test-suite-audit/near-duplicates.tsv"),
		unpublishedAddition("workspace-retention.md"),
		tombstoned("ONBOARDING.md", "/docs/project-onboarding"),
		tombstoned("bootstrap.md", "/docs/bootstrap"),
		unpublishedDeletion("examples/non-code-artifact/README.md"),
		unpublishedDeletion("examples/non-code-artifact/WORKFLOW.md"),
		unpublishedDeletion("examples/non-code-artifact/output/package-approved-newsletter/manifest.json"),
		unpublishedDeletion("examples/non-code-artifact/seed/01-research-brief.json"),
		unpublishedDeletion("examples/non-code-artifact/seed/02-review-package.json"),
		tombstoned("execution-seams.md", "/docs/execution-seams"),
		tombstoned("merge-train.md", "/docs/merge-train"),
		tombstoned("multi-project.md", "/docs/multi-project"),
		unpublishedDeletion("parity-audit.md"),
		tombstoned("retrospection.md", "/docs/retrospection"),
		tombstoned("scheduled-routines.md", "/docs/scheduled-operations"),
		unpublishedDeletion("templates/WORKFLOW.github_local.md"),
		unpublishedDeletion("templates/WORKFLOW.non_code_artifact.md"),
		unpublishedDeletion("templates/detent.github_local.yaml"),
		unpublishedDeletion("templates/detent.non_code_artifact.yaml"),
		tombstoned("workflow-overlays.md", "/docs/workflow-overlays"),
		// v0.164.2 -> v0.170.0: f8d2b7571 removed these unpublished sources.
		deletedIn170("artifact-access-contract.md"),
		deletedIn170("artifacts-deployment.md"),
		deletedIn170("branching.md"),
		deletedIn170("brand/detent-mark-mono.svg"),
		deletedIn170("brand/detent-mark.svg"),
		deletedIn170("cloud-attachments.md"),
		deletedIn170("cloud-domain-migration.md"),
		deletedIn170("cloud-hub-rfc.md"),
		deletedIn170("cloud-pilot-evidence.md"),
		deletedIn170("cloud-workflow-migration.md"),
		deletedIn170("comparison.md"),
		deletedIn170("conversation/configuration-map.md"),
		deletedIn170("conversation/decisions.md"),
		deletedIn170("conversation/design-inventory.md"),
		deletedIn170("conversation/operations.md"),
		deletedIn170("deployment-mcp-fixtures.md"),
		deletedIn170("design-system/color-review.md"),
		deletedIn170("design-system/workpad.md"),
		deletedIn170("development.md"),
		deletedIn170("examples/detent-cloud-migration-workflow.json"),
		deletedIn170("github-profiles.md"),
		deletedIn170("hosted-billing.md"),
		deletedIn170("hosted-identity.md"),
		deletedIn170("instruction-activity-audit.md"),
		deletedIn170("instruction-cost.md"),
		deletedIn170("local-board-migration.md"),
		deletedIn170("monthly-budgets.md"),
		deletedIn170("native-implementation-review-rollout.md"),
		deletedIn170("native-issue-archive.md"),
		deletedIn170("redesign-contrast.md"),
		deletedIn170("release.md"),
		deletedIn170("scheduled-cloud-diagnostics.md"),
		deletedIn170("sprite-usage.md"),
		deletedIn170("sprites-cloud-runners-spike.md"),
		deletedIn170("structured-workpad-signaling-migration.md"),
		deletedIn170("superpowers/specs/2026-09-11-merge-lane-operator-invariants-design.md"),
		deletedIn170("templates/WORKFLOW.issue_field.md"),
		deletedIn170("templates/WORKFLOW.label.md"),
		deletedIn170("templates/WORKFLOW.project_v2.md"),
		deletedIn170("templates/blocked-handoff.md"),
		deletedIn170("templates/detent-orchestration-workflow.patch"),
		deletedIn170("templates/detent.issue_field.yaml"),
		deletedIn170("templates/detent.label.yaml"),
		deletedIn170("templates/detent.project_v2.yaml"),
		deletedIn170("templates/onboarding-legacy-paragraphs.md"),
		deletedIn170("templates/templates.go"),
		deletedIn170("test-suite-audit.md"),
		deletedIn170("thread-resume-spike.md"),
		deletedIn170("validation/test-suite-audit/codex-review-keep.tsv"),
		deletedIn170("validation/test-suite-audit/codex-verify-25.tsv"),
		deletedIn170("validation/test-suite-audit/deleted.tsv"),
		deletedIn170("validation/test-suite-audit/near-duplicates.tsv"),
		deletedIn170("workflow-layout-migration.md"),
		deletedIn170("workspace-retention.md"),
		// v0.164.2 -> v0.194.0: publish new backend/architecture docs, classify examples, and record upstream deletions.
		publishedIn194("antigravity.md", "/docs/antigravity"),
		publishedIn194("architecture/multi-tenancy.md", "/docs/multi-tenancy"),
		unpublishedAdditionIn194("examples/cloud/detent-cloud.service.d/socket.conf"),
		unpublishedAdditionIn194("examples/cloud/detent-cloud.socket"),
		unpublishedAdditionIn194("examples/cloud/socket-activation.md"),
		unpublishedAdditionIn194("examples/hub/detent-hub.service.d/socket.conf"),
		unpublishedAdditionIn194("examples/hub/detent-hub.socket"),
		deletedIn194("artifact-access-contract.md"),
		deletedIn194("artifacts-deployment.md"),
		deletedIn194("branching.md"),
		deletedIn194("brand/detent-mark-mono.svg"),
		deletedIn194("brand/detent-mark.svg"),
		deletedIn194("cloud-attachments.md"),
		deletedIn194("cloud-domain-migration.md"),
		deletedIn194("cloud-hub-rfc.md"),
		deletedIn194("cloud-pilot-evidence.md"),
		deletedIn194("cloud-workflow-migration.md"),
		deletedIn194("comparison.md"),
		deletedIn194("conversation/configuration-map.md"),
		deletedIn194("conversation/decisions.md"),
		deletedIn194("conversation/design-inventory.md"),
		deletedIn194("conversation/operations.md"),
		deletedIn194("deployment-mcp-fixtures.md"),
		deletedIn194("design-system/color-review.md"),
		deletedIn194("design-system/workpad.md"),
		deletedIn194("development.md"),
		deletedIn194("examples/detent-cloud-migration-workflow.json"),
		deletedIn194("github-profiles.md"),
		deletedIn194("hosted-billing.md"),
		deletedIn194("hosted-identity.md"),
		deletedIn194("instruction-activity-audit.md"),
		deletedIn194("instruction-cost.md"),
		deletedIn194("local-board-migration.md"),
		deletedIn194("monthly-budgets.md"),
		deletedIn194("native-implementation-review-rollout.md"),
		deletedIn194("native-issue-archive.md"),
		deletedIn194("redesign-contrast.md"),
		deletedIn194("release.md"),
		deletedIn194("scheduled-cloud-diagnostics.md"),
		deletedIn194("sprite-usage.md"),
		deletedIn194("sprites-cloud-runners-spike.md"),
		deletedIn194("structured-workpad-signaling-migration.md"),
		deletedIn194("superpowers/specs/2026-09-11-merge-lane-operator-invariants-design.md"),
		deletedIn194("templates/WORKFLOW.issue_field.md"),
		deletedIn194("templates/WORKFLOW.label.md"),
		deletedIn194("templates/WORKFLOW.project_v2.md"),
		deletedIn194("templates/blocked-handoff.md"),
		deletedIn194("templates/detent-orchestration-workflow.patch"),
		deletedIn194("templates/detent.issue_field.yaml"),
		deletedIn194("templates/detent.label.yaml"),
		deletedIn194("templates/detent.project_v2.yaml"),
		deletedIn194("templates/onboarding-legacy-paragraphs.md"),
		deletedIn194("templates/templates.go"),
		deletedIn194("test-suite-audit.md"),
		deletedIn194("thread-resume-spike.md"),
		deletedIn194("validation/test-suite-audit/codex-review-keep.tsv"),
		deletedIn194("validation/test-suite-audit/codex-verify-25.tsv"),
		deletedIn194("validation/test-suite-audit/deleted.tsv"),
		deletedIn194("validation/test-suite-audit/near-duplicates.tsv"),
		deletedIn194("workflow-layout-migration.md"),
		deletedIn194("workspace-retention.md"),
	},
}

const (
	release057 = "1543929187369eca2703abd2a655cf86e9e5d83e"
	release164 = "13d15fec6a142058dd74d1275256bfa261442958"
	release170 = "57bd43c9b797ff2c012c1fa327b947137935008f"
	release194 = "d9f7c73fda0903517ac64de1715ea39054377e36"
)

func published(currentPath, publicPath string) InventoryDecision {
	return InventoryDecision{FromCommit: release057, ToCommit: release164, Kind: ChangeAdded, CurrentPath: currentPath, Resolution: ResolutionPublished, PublicPath: publicPath}
}

func unpublishedAddition(currentPath string) InventoryDecision {
	return InventoryDecision{FromCommit: release057, ToCommit: release164, Kind: ChangeAdded, CurrentPath: currentPath, Resolution: ResolutionUnpublished}
}

func tombstoned(previousPath, publicPath string) InventoryDecision {
	return InventoryDecision{FromCommit: release057, ToCommit: release164, Kind: ChangeDeleted, PreviousPath: previousPath, Resolution: ResolutionTombstone, PublicPath: publicPath}
}

func unpublishedDeletion(previousPath string) InventoryDecision {
	return InventoryDecision{FromCommit: release057, ToCommit: release164, Kind: ChangeDeleted, PreviousPath: previousPath, Resolution: ResolutionUnpublished}
}

func deletedIn170(previousPath string) InventoryDecision {
	return InventoryDecision{FromCommit: release164, ToCommit: release170, Kind: ChangeDeleted, PreviousPath: previousPath, Resolution: ResolutionUnpublished}
}

func publishedIn194(currentPath, publicPath string) InventoryDecision {
	return InventoryDecision{FromCommit: release164, ToCommit: release194, Kind: ChangeAdded, CurrentPath: currentPath, Resolution: ResolutionPublished, PublicPath: publicPath}
}

func unpublishedAdditionIn194(currentPath string) InventoryDecision {
	return InventoryDecision{FromCommit: release164, ToCommit: release194, Kind: ChangeAdded, CurrentPath: currentPath, Resolution: ResolutionUnpublished}
}

func deletedIn194(previousPath string) InventoryDecision {
	return InventoryDecision{FromCommit: release164, ToCommit: release194, Kind: ChangeDeleted, PreviousPath: previousPath, Resolution: ResolutionUnpublished}
}
