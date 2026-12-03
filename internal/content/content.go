// Package content holds the site's factual copy in one place.
//
// Every claim here is traceable to the Detent repository — README.md,
// detent.yaml, WORKFLOW.md, docs/concepts.md, docs/cloud-onboarding.md,
// docs/hosted-allowances.md, docs/hub-self-hosting.md, or docs/antigravity.md.
// Nothing in this package is invented, and nothing describes behavior the
// repository cannot substantiate.
package content

import (
	"context"

	"detent.build/internal/ctxkeys"
	"detent.build/internal/docs"
)

const (
	RepoURL           = docs.SourceRepository
	DetentConfigURL   = RepoURL + "/blob/main/detent.yaml"
	DetentWorkflowURL = RepoURL + "/blob/main/WORKFLOW.md"
	ReleasesURL       = "https://github.com/digitaldrywood/detent/releases"
	LicenseURL        = "https://github.com/digitaldrywood/detent/blob/main/LICENSE"
	IssuesURL         = "https://github.com/digitaldrywood/detent/issues"
	ContributingURL   = "https://github.com/digitaldrywood/detent/blob/main/CONTRIBUTING.md"
	CodexCLIURL       = "https://github.com/openai/codex"

	DocsBase = RepoURL + "/blob/" + docs.CommitSHA + "/docs/"

	// CloudURL is the Detent Cloud sign-in screen. cloud.detent.build serves it
	// at the root; /login is not a route there.
	CloudURL       = "https://cloud.detent.build/"
	CloudSignUpURL = CloudURL + "auth/oidc/start?screen_hint=sign-up"
	ContactURL     = "mailto:" + LegalContactEmail

	// Version is the fallback release tag when the GitHub releases watcher is
	// disabled or has not refreshed yet. TestVersionMatchesBare keeps Version
	// and VersionBare in sync.
	Version     = "v0.194.0"
	VersionBare = "0.194.0"
	License     = "FSL-1.1-ALv2"

	HomeTitle       = "Agent work orchestration"
	HomeHeadline    = "Run coding agents against your process, not in a chat window."
	HomeDescription = "Detent is an orchestration layer for agent work. Put issues on a board whose lanes and gates you define; " +
		"Detent runs each ready issue on a machine you control using Codex, Claude Code, or Antigravity, checks the result against your gates, and lands changes one at a time. " +
		"Start free on Detent Cloud, or self-host the Hub."
	HomeHeroDeckBeforeTodo = "Put an issue in "
	HomeHeroDeckAfterTodo  = ". A runner on a machine you control picks it up, runs Claude Code, Codex, Antigravity, or OpenCode against the " +
		"workflow checked into your repo, checks the result against your gates, and lands accepted changes one at a time."
	HomeHeroStatement = "Start free on Detent Cloud with 2 concurrent runs and no card, using the agent logins you already pay for—or self-host the same Hub."

	DetentREADMEURL             = RepoURL + "/blob/" + docs.CommitSHA + "/README.md"
	DefiniteStatesHeading       = "Why it's called Detent"
	DefiniteStatesDefinition    = "A detent is the catch that holds a moving part at a fixed stop until you release it, like the click-stop on a dial. Detent holds each piece of work at a defined state on the board and only moves it forward when the gate you configured clears."
	DefiniteStatesWhereQuestion = "Where is the work?"
	DefiniteStatesWhereAutonomy = "Buried in a chat session you have to read through to see what happened."
	DefiniteStatesWhereDetent   = "In a named lane on the board, with its live runner, model, and check status visible."
	DefiniteStatesWaitQuestion  = "What is it waiting on?"
	DefiniteStatesWaitAutonomy  = "You, to notice it stopped and tell it what to do next."
	DefiniteStatesWaitDetent    = "Whatever gate you configured: your check command, an automated validator, a security audit, or a person in Human Review."
	DefiniteStatesMoveQuestion  = "Who moves it forward?"
	DefiniteStatesMoveAutonomy  = "You, by steering the agent one prompt at a time."
	DefiniteStatesMoveDetent    = "The runtime when your gate passes, or you when you approve or move the card."
	DefiniteStatesLaneRail      = "Every item sits in a state your workflow defines, so you can check the board instead of scrolling through five open agent transcripts."

	// StartWithAIPrompt mirrors the quick-connect AI setup prompt in
	// web/conversation/src/app/fleet/EnrollRunner.tsx in digitaldrywood/detent.
	StartWithAIPrompt = "Help me connect this computer and repository to Detent Cloud:\n" +
		"1. Check if `detent` is already installed using `command -v detent` and `detent version`. If not installed, install it with `brew install digitaldrywood/tap/detent` (or `curl -fsSL https://raw.githubusercontent.com/digitaldrywood/detent/main/install.sh | sh`). If already installed, check whether it is out of date and ask me before updating.\n" +
		"2. Check which supported Detent coding CLIs are installed and signed in (`claude`, `codex`, `agy`, or `opencode`) and check GitHub access (`gh auth status` for private repos). Only one signed-in coding CLI is needed: if one is ready, use it; if more than one is available, ask me which one to use; if none are signed in, tell me which login command to run.\n" +
		"3. From the root of this repository, run `detent connect`. It will open my browser so I can approve this computer, install the background runner, and link the repo (no tokens are needed in chat).\n" +
		"4. If this repository does not have `detent.yaml` and `WORKFLOW.md` yet, help me create starter files and run `detent doctor` to confirm everything is ready."
)

var versionAvailability = []VersionAvailability{
	{
		FeatureID:       "per-project-github-webhook-freshness",
		FeatureName:     "Per-project GitHub webhook freshness",
		SourcePath:      "webhook-freshness.md",
		IntroducedBy:    RepoURL + "/pull/1145",
		VerifiedVersion: "v0.27.0",
		VerificationMethod: "PR #1145 carries the per-project routing behavior, and the focused GitHub webhook tests pass " +
			"against the v0.27.0 tagged tree.",
		Confidence: VersionAvailabilityAvailable,
	},
}

// Doc returns a link to a document in the Detent repository.
func Doc(sourcePath string) string {
	if publicPath, ok := docs.PublicPath(sourcePath); ok {
		return publicPath
	}
	return DocsBase + sourcePath
}

// VersionFromCtx returns the release tag for this request. A background
// watcher refreshes it from the GitHub releases API; when that is disabled or
// has not succeeded yet, this falls back to the compiled-in Version so a page
// never renders an empty release.
func VersionFromCtx(ctx context.Context) string {
	if v, ok := ctx.Value(ctxkeys.Version).(string); ok && v != "" {
		return v
	}
	return Version
}

// Lane is one configured state on the board.
type Lane struct {
	Name  string
	Slug  string
	Blurb string
}

// Lanes is the delivery path in Detent's own production workflow.
var Lanes = []Lane{
	{"Todo", "todo", "Ready for a runner to pick up as soon as capacity and dependencies allow."},
	{"In Progress", "in-progress", "An agent (Codex, Claude Code, or Antigravity) is actively working in an isolated Git worktree on its own branch."},
	{"Human Review", "human-review", "Optional human gate. When review.human is true, the Change Request waits here until you approve it or request changes."},
	{"Rework", "rework", "A failed check, review finding, or landing conflict sent the work back with the failure output for another pass."},
	{"Merging", "merging", "The runner that holds the project lands the accepted change on the base branch with plain git, one change at a time."},
	{"Done", "done", "Landed on the base branch, or closed when no source change is needed."},
}

// Step is one numbered stage in the how-it-works flow, drawn from the
// README's "How it works" section.
type Step struct {
	Num     int
	Title   string
	Body    string
	Detail  string
	DocPath string
	DocName string
}

var Steps = []Step{
	{
		Num:     1,
		Title:   "Start on Detent Cloud or self-host the Hub",
		Body:    "The Hub holds your board, issues, Change Requests, chat threads, and project policy. Use Detent Cloud, or run the same Hub binary on your own PostgreSQL-backed host.",
		Detail:  "Detent Cloud's Free plan needs no credit card. Self-hosting is free and requires no Detent Cloud account.",
		DocPath: "cloud-onboarding.md",
		DocName: "Cloud onboarding",
	},
	{
		Num:     2,
		Title:   "Run detent connect on your machine",
		Body:    "Run detent connect from your repository. It detects your local coding CLIs (Claude Code, Codex, Antigravity, OpenCode), signs in via your browser with no tokens to paste, installs the background runner, and offers to link the repo.",
		Detail:  "Your code and model credentials stay on your runner—a laptop, build server, VM, or Fly Sprite.",
		DocPath: "sprite-runners.md",
		DocName: "Runners on Fly Sprites",
	},
	{
		Num:   3,
		Title: "Commit detent.yaml and WORKFLOW.md",
		Body:  "detent.yaml defines your lanes, gate command, review policy, and limits. WORKFLOW.md tells the agent how to work in your repository and what done looks like.",
		Detail: "Trusted workflow definitions from your default branch apply automatically. You can let Codex or Claude Code draft both files for you with the setup prompt.",
		DocPath: "concepts.md",
		DocName: "Concepts",
	},
	{
		Num:     4,
		Title:   "Drop an issue in Todo",
		Body:    "An available runner claims the issue, creates an isolated Git worktree, and launches your configured agent with the issue and WORKFLOW.md. The card moves to In Progress.",
		Detail:  "The agent works on its own branch and runs your checks. When it finishes, the runner publishes a Change Request on the Hub with the diff.",
		DocPath: "concepts.md",
		DocName: "Board states",
	},
	{
		Num:   5,
		Title: "Your gates check the work",
		Body:  "With review.human: false, an accepted change moves straight to Merging. With review.human: true, it pauses in Human Review until someone approves it or requests changes.",
		Detail: "You can also enable an automated validator and a per-change security audit. Failed checks send the item to Rework with the exact output.",
		DocPath: "native-review.md",
		DocName: "Native review",
	},
	{
		Num:     6,
		Title:   "Changes land one at a time",
		Body:    "In Merging, the runner lands each accepted change on your base branch with plain git, one at a time, then moves the issue to Done.",
		Detail:  "If a change can't land cleanly, it returns to Rework with the reason instead of breaking your base branch.",
		DocPath: "concepts.md",
		DocName: "Board states",
	},
}

// ProofPoint is a substantiated claim for the open-source/source page.
type ProofPoint struct {
	Title string
	Body  string
}

var ProofPoints = []ProofPoint{
	{"Free to start", "Detent Cloud's Free plan needs no card: 2 concurrent runs, with unlimited projects, members, repositories, and runners."},
	{"Free to self-host", "Run the same Hub binary on your own PostgreSQL-backed host with no Cloud account, subscription, or billing."},
	{"Runs on your machines", "Runners keep your repo checkout, toolchain, and Codex, Claude Code, or Antigravity login. Detent stores no model credentials."},
	{"Serialized landing", "Accepted changes land on the base branch one at a time after your gates clear. Anything that can't land goes back to Rework with its reason."},
	{"Flexible runner fleet", "Enroll laptops, build servers, VMs, or Fly Sprites, and choose which projects each runner is allowed to pick up."},
	{"Predictable concurrency", "Concurrent work is counted per organization. When all slots are busy, ready issues wait in their lane until a slot frees up."},
	{"Built-in MCP server", "The Hub exposes its board, issues, changes, runners, and settings over MCP so your own agents can file issues and inspect runs."},
	{"Source available", "Licensed under FSL-1.1-ALv2. Every release converts to Apache 2.0 two years after publication."},
}

// InstallTarget is one platform tab on the install surface.
type InstallTarget struct {
	Key      string
	Label    string
	Shell    string
	Primary  Command
	Others   []Command
	Footnote string
}

// Command is a single copyable install command with a plain-English caption.
type Command struct {
	Caption string
	Cmd     string
}

var InstallTargets = []InstallTarget{
	{
		Key:     "macos",
		Label:   "macOS",
		Shell:   "sh",
		Primary: Command{"Install with Homebrew", "brew install digitaldrywood/tap/detent"},
		Others: []Command{
			{"Or use the shell installer (verifies SHA-256 checksums)", "curl -fsSL https://raw.githubusercontent.com/digitaldrywood/detent/main/install.sh | sh"},
		},
		Footnote: "Upgrade Homebrew installs with brew upgrade digitaldrywood/tap/detent.",
	},
	{
		Key:     "linux",
		Label:   "Linux",
		Shell:   "sh",
		Primary: Command{"Shell installer (downloads the release archive and verifies its SHA-256 checksum)", "curl -fsSL https://raw.githubusercontent.com/digitaldrywood/detent/main/install.sh | sh"},
		Others: []Command{
			{"Or install a native .deb package",
				"DETENT_VERSION=" + VersionBare + " DETENT_ARCH=amd64 \\\n" +
					"  curl -LO \"https://github.com/digitaldrywood/detent/releases/download/v${DETENT_VERSION}/detent_${DETENT_VERSION}_linux_${DETENT_ARCH}.deb\" \\\n" +
					"  && sudo apt install \"./detent_${DETENT_VERSION}_linux_${DETENT_ARCH}.deb\""},
			{"Or install a native .rpm package",
				"DETENT_VERSION=" + VersionBare + " DETENT_ARCH=amd64 \\\n" +
					"  curl -LO \"https://github.com/digitaldrywood/detent/releases/download/v${DETENT_VERSION}/detent_${DETENT_VERSION}_linux_${DETENT_ARCH}.rpm\" \\\n" +
					"  && sudo rpm -Uvh \"./detent_${DETENT_VERSION}_linux_${DETENT_ARCH}.rpm\""},
			{"Homebrew works on Linux too", "brew install digitaldrywood/tap/detent"},
		},
		Footnote: "The shell installer writes to /usr/local/bin when writable, otherwise $HOME/.local/bin. Set DETENT_INSTALL_DIR to override.",
	},
	{
		Key:     "windows",
		Label:   "Windows",
		Shell:   "powershell",
		Primary: Command{"Install with Winget", "winget install --id DigitalDrywood.Detent --source winget"},
		Others: []Command{
			{"Or install with Scoop", "scoop bucket add digitaldrywood https://github.com/digitaldrywood/scoop-bucket\nscoop install detent"},
			{"Or use the PowerShell installer", "irm https://raw.githubusercontent.com/digitaldrywood/detent/main/install.ps1 | iex"},
		},
		Footnote: "The PowerShell installer verifies the SHA-256 checksum, installs to %LOCALAPPDATA%\\detent\\bin, and adds it to your user PATH.",
	},
	{
		Key:     "source",
		Label:   "Source",
		Shell:   "sh",
		Primary: Command{"Build from a verified release source archive (needs Go 1.27.3)", "go build -trimpath -ldflags \"$(cat BUILD_LDFLAGS)\" -o detent ./cmd/detent"},
		Others: []Command{
			{"Or run the repository-local installer from a git checkout (needs Go 1.27.3 and Node 24)", "./install.sh"},
		},
		Footnote: "Download detent_<version>_source.tar.gz from GitHub Releases and verify its checksums before building. Raw git checkouts need Node 24 and make build for the embedded web app.",
	},
}

// Requirement is one prerequisite for a first run.
type Requirement struct {
	Name     string
	Detail   string
	Verify   string
	Optional bool
}

var Requirements = []Requirement{
	{
		Name:   "A Hub to connect to",
		Detail: "Create a free Detent Cloud organization (detent connect signs you in via your browser), or point your runner at a self-hosted Hub URL.",
		Verify: "detent connect --help",
	},
	{
		Name:   "A signed-in agent CLI on the runner",
		Detail: "detent connect automatically detects Claude Code, Codex CLI, Antigravity (agy), and OpenCode, plus Pi or Ollama. Detent uses the sign-in already on that machine and stores no model credentials.",
		Verify: "claude auth status · codex login status",
	},
	{
		Name:   "Git and your project's build tools",
		Detail: "The runner clones linked repositories under its workspace root and runs your gate command locally, so whatever tools your build and tests need should be installed there.",
		Verify: "git --version",
	},
	{
		Name:     "PostgreSQL (self-hosted Hub only)",
		Detail:   "Only needed if you run your own Hub. Detent Cloud manages the Hub and database for you; runners never connect to a database.",
		Verify:   "psql --version",
		Optional: true,
	},
}

// Card is one work item sitting in a lane on the example board.
type Card struct {
	Ref    string
	Repo   string
	Title  string
	Status string
	Tone   string
	Held   bool
}

// BoardColumn is a lane on the example board with the cards currently in it.
type BoardColumn struct {
	Lane     Lane
	Count    string
	Cards    []Card
	Overflow string
}

// Board illustrates Detent's production delivery path with real merged work
// from digitaldrywood/detent.
var Board = []BoardColumn{
	{
		Lane:  Lanes[0],
		Count: "2",
		Cards: []Card{
			{Ref: "#1626", Repo: "detent", Title: "feat(admission): surface pending proposals"},
			{Ref: "#1619", Repo: "detent", Title: "feat(health): surface stranded active work"},
		},
	},
	{
		Lane:  Lanes[1],
		Count: "2",
		Cards: []Card{
			{Ref: "#1614", Repo: "detent", Title: "chore(safety): guard dispatch capacity paths",
				Status: "agent working", Tone: "ok"},
			{Ref: "#1611", Repo: "detent", Title: "fix(scheduler): clean orphan cycle state",
				Status: "make check running", Tone: "ok"},
		},
	},
	{
		Lane:  Lanes[2],
		Count: "1",
		Cards: []Card{
			{Ref: "#1585", Repo: "detent", Title: "fix(orchestrator): add token progress brake",
				Status: "waiting for approval", Tone: "warn", Held: true},
		},
	},
	{
		Lane:  Lanes[3],
		Count: "1",
		Cards: []Card{
			{Ref: "#1593", Repo: "detent", Title: "fix(board): collapse staleness warnings",
				Status: "2 review threads open", Tone: "info"},
		},
	},
	{
		Lane:  Lanes[4],
		Count: "1",
		Cards: []Card{
			{Ref: "#1628", Repo: "detent", Title: "docs(cli): refresh version output example",
				Status: "rebased, landing next", Tone: "ok"},
		},
	},
	{
		Lane:  Lanes[5],
		Count: MergedPRs,
		Cards: []Card{
			{Ref: "#1624", Repo: "detent", Title: "test(project): relax watcher deadlock guard",
				Status: "landed", Tone: "ok"},
		},
	},
}

// MergedPRs is the number of pull requests landed on digitaldrywood/detent:
//
//	git log --format='%s' | rg -c '\(#[0-9]+\)$'
const MergedPRs = "3272"

const BoardLabel = "example snapshot"

const (
	DashboardLaneHeading     = "How Detent's own delivery lanes are configured"
	HowItWorksStateHeading   = "A workflow-defined state machine"
	HowItWorksStateDetail    = "Every project defines its own lanes in detent.yaml. These six are Detent's main delivery path; its full board also includes Backlog, Blocked, and Cancelled."
	OpenGraphDefaultImageAlt = "Detent social card showing how issues move through workflow-defined lanes, gates, and serialized landing."
)

// BoardCaption explains that the illustrated board uses real merged items
// arranged across lanes as an example.
const BoardCaption = "Example layout using Detent's own production lanes and real merged items from digitaldrywood/detent (" + MergedPRs + " landed PRs to date). Every project defines its own lanes in detent.yaml."

// MergeTrainStage is one step in the serialized landing diagram.
type MergeTrainStage struct {
	Label string
	Tone  string
}

var MergeTrain = []MergeTrainStage{
	{"accepted changes queue", ""},
	{"Merging", "info"},
	{"land on base branch", "ok"},
	{"Done", ""},
}

const (
	LegalOperator      = "Digital Drywood"
	LegalContactEmail  = "cory@lanou.com"
	LegalEffectiveDate = "September 30, 2026"
)

type LegalLink struct {
	Label string
	URL   string
}

type LegalSection struct {
	Heading    string
	Paragraphs []string
	Links      []LegalLink
}

type LegalPage struct {
	Title        string
	Path         string
	Description  string
	Introduction string
	Sections     []LegalSection
}

var PrivacyPolicy = LegalPage{
	Title:        "Privacy Policy",
	Path:         "/privacy",
	Description:  "How Detent handles website visits, Cloud accounts, Google sign-in, organization content, billing, and requests about your data.",
	Introduction: "This policy covers the public detent.build website and Detent Cloud at cloud.detent.build, operated by " + LegalOperator + ".",
	Sections: []LegalSection{
		{
			Heading: "Visiting the website",
			Paragraphs: []string{
				"The public website can be read without an account. Its application does not use advertising trackers, third-party analytics scripts, or tracking cookies. Your light or dark theme preference is saved in your browser's local storage.",
				"Our servers and hosting infrastructure process technical information needed to deliver the site and diagnose problems. Application request logs include your IP address, requested URL, request identifier, response status, response size, and timing. Avoid placing sensitive information in URLs.",
			},
		},
		{
			Heading: "Accounts and Google sign-in",
			Paragraphs: []string{
				"Detent Cloud uses WorkOS for authentication. We process your email address, WorkOS user identifier, organization memberships and roles, and session information to identify you and control access. Authentication cookies maintain your Cloud session and protect sign-in transactions.",
				"When Google sign-in is available and you choose it, Google shares the basic account information you authorize with WorkOS, such as your email address, name, and profile picture. Detent uses the resulting verified identity to sign you in and associate you with your Detent account. Google sign-in requests basic identity scopes only; it does not request access to Gmail, Drive, or Calendar.",
				"Google sign-in data is used for authentication, account administration, and security. We do not sell that data, use it for advertising, or use it to train general-purpose AI models. Our use and transfer of information received from Google APIs follows the Google API Services User Data Policy, including its Limited Use requirements.",
			},
			Links: []LegalLink{
				{"WorkOS privacy policy", "https://workos.com/legal/privacy"},
				{"Google API Services User Data Policy", "https://developers.google.com/terms/api-services-user-data-policy"},
			},
		},
		{
			Heading: "Organization content and execution",
			Paragraphs: []string{
				"Cloud stores the collaboration data you and your organization submit, including projects, issues, comments, conversations, workflow settings, run history, and access records. Text or attachments you submit may contain source code or other sensitive material. Organization members can access information according to their assigned permissions.",
				"Runners execute work on their configured machines using the provider and repository access configured there. Cloud does not automatically clone repositories or collect raw worktrees and execution credentials. Content you deliberately submit, import, or upload can be stored or relayed by Cloud; choosing hosted artifact storage changes where those artifacts are held.",
				"A workflow, conversation, or integration can send the content needed for your request to the model, repository, or storage provider you configure. Those providers have their own terms and data practices. Check your workflow and provider settings before submitting sensitive information.",
			},
		},
		{
			Heading: "Billing and service operation",
			Paragraphs: []string{
				"When you purchase Cloud hosting, Stripe processes checkout and payment details. Detent stores the customer and subscription references, plan and payment status, and billing events needed to administer access. Card information entered in Stripe-hosted checkout is processed by Stripe.",
				"Cloud records operational information such as request and heartbeat counts, response sizes, service health, artifact usage, and security or administrative events. We use this information to operate the service, administer plans, investigate failures, and prevent abuse.",
			},
			Links: []LegalLink{{"Stripe privacy policy", "https://stripe.com/privacy"}},
		},
		{
			Heading: "How information is shared",
			Paragraphs: []string{
				"Information is processed by the service providers needed to deliver Detent, including WorkOS for authentication, Stripe for billing, and DigitalOcean for hosted infrastructure. Organization content is shared with authorized collaborators and with integrations or execution providers selected for your work.",
				"We may disclose information when required by law or when necessary to investigate abuse, protect the service, or respond to a security incident. If you contact us for support, we process the information you provide to handle your request.",
			},
			Links: []LegalLink{{"DigitalOcean privacy policy", "https://www.digitalocean.com/legal/privacy-policy"}},
		},
		{
			Heading: "Protecting information",
			Paragraphs: []string{
				"The public website and Cloud use HTTPS to protect browser traffic in transit. Cloud requires authenticated access and checks organization permissions before returning protected data. Protect your own sessions, runner machines, and integration credentials, and contact us if you suspect unauthorized access.",
			},
		},
		{
			Heading: "Retention, access, and deletion",
			Paragraphs: []string{
				"Cloud collaboration history is durable data, not a temporary analytics buffer. We retain information as needed to provide the service and handle security, billing, and legal obligations. Deleting an item or closing an account does not necessarily erase every related audit record or backup immediately.",
				"Contact " + LegalContactEmail + " to request access to, correction of, or deletion of your personal information or Cloud account. We may need to verify your identity and authority over organization data. Shared organization records may need to remain available to other authorized members, and limited records may be retained for billing, security, or legal reasons.",
				"You can revoke Detent's Google connection through your Google Account settings. Revoking Google access stops that connection; it does not by itself delete your Detent account or organization content. Contact us separately if you also want that data removed.",
			},
			Links: []LegalLink{
				{"Request help with your data", "mailto:" + LegalContactEmail},
				{"Manage Google Account connections", "https://myaccount.google.com/connections"},
			},
		},
		{
			Heading: "Self-hosted Detent and policy updates",
			Paragraphs: []string{
				"When you run Detent yourself, your instance operator controls its storage, authentication, logs, integrations, and retention. This policy describes the public website and our Cloud service; it does not replace the policies of a separately operated instance or your chosen providers.",
				"We publish updates to this policy on this page and update its effective date. Questions about this policy or your information can be sent to " + LegalContactEmail + ".",
			},
			Links: []LegalLink{{"Terms of Service", "/terms"}},
		},
	},
}

var TermsOfService = LegalPage{
	Title:        "Terms of Service",
	Path:         "/terms",
	Description:  "Terms for the detent.build website and Detent Cloud, including accounts, organization content, execution, billing, and the separate software license.",
	Introduction: "These terms cover the detent.build website and Detent Cloud service operated by " + LegalOperator + ". By using these services, you agree to these terms.",
	Sections: []LegalSection{
		{
			Heading: "Cloud service and open-source software",
			Paragraphs: []string{
				"Detent Cloud provides hosted collaboration and coordination for your organization. The Detent software is separately distributed under the FSL-1.1-ALv2 license. These service terms do not replace that license or restrict the rights it grants for self-hosted use.",
				"You must be legally able to agree to these terms. If you use Cloud for an organization, you must have authority to act for it. Your use of Google, WorkOS, Stripe, repository hosts, and model providers is also subject to the applicable provider agreements.",
			},
			Links: []LegalLink{{"Detent software license", LicenseURL}},
		},
		{
			Heading: "Accounts and organization access",
			Paragraphs: []string{
				"Provide accurate account information and protect your authentication sessions, runner credentials, and integration access. You are responsible for the actions you authorize through your account and configured runners. Tell us promptly if you believe your account has been compromised.",
				"Organization owners and administrators manage memberships, project access, and configuration. Only connect repositories, machines, services, and data that you have permission to use. Keep the permissions you grant appropriate to the work you intend Detent to perform.",
			},
		},
		{
			Heading: "Your content and automated work",
			Paragraphs: []string{
				"You retain your rights in the content you submit. You give us permission to store, process, display, and transmit that content as needed to provide the service, including to authorized organization members and the providers configured for your work. You are responsible for having the rights and permissions needed to submit it.",
				"Detent can coordinate agents that modify files, run commands, and interact with connected services. You control their configuration and authorization. Generated output can be incorrect or unsafe; review the work and choose appropriate tests, approval gates, and access limits before relying on it or deploying it.",
			},
		},
		{
			Heading: "Acceptable use",
			Paragraphs: []string{
				"Use the service lawfully and respect other people's rights. Do not attempt unauthorized access, steal credentials, disrupt the service, distribute malicious software, or bypass another organization's permissions or service limits.",
				"We may restrict or suspend access when needed to address abuse, a security incident, a legal requirement, or a violation of these terms. Contact us if you believe access has been restricted in error.",
			},
		},
		{
			Heading: "Plans and billing",
			Paragraphs: []string{
				"Any paid Cloud plan is offered with its price and billing details at checkout. Review those details before purchasing. Stripe processes payments and subscription management. Model-provider charges and the costs of your machines or other connected services are separate from Cloud hosting charges.",
				"Contact " + LegalContactEmail + " with subscription, cancellation, or payment questions. These terms do not promise a permanent price, plan allowance, or availability of a particular hosted feature.",
			},
		},
		{
			Heading: "Availability and ending use",
			Paragraphs: []string{
				"Cloud and its integrations depend on software, networks, and external providers. We do not guarantee uninterrupted service, error-free operation, or the accuracy of generated work. Keep copies of information you need and review the permissions and actions of your configured agents.",
				"You may stop using the service at any time. Contact us to request account or organization closure, or to discuss access to your data. Data handling after closure is described in the Privacy Policy. Nothing in these terms excludes rights that cannot be waived under applicable law.",
			},
			Links: []LegalLink{{"Privacy Policy", "/privacy"}},
		},
		{
			Heading: "Changes and contact",
			Paragraphs: []string{
				"We publish revised terms here with an updated effective date. Changes apply to use of the service after that date. If you disagree with revised terms, stop using Cloud and contact us about closing your account.",
				"Questions about these terms or the service can be sent to " + LegalContactEmail + ".",
			},
			Links: []LegalLink{{"Contact " + LegalOperator, "mailto:" + LegalContactEmail}},
		},
	},
}

// Plan is one Detent Cloud tier. Every value is copied from the capacity
// catalog in docs/hosted-allowances.md; the tiers differ only in price and
// concurrent work.
type Plan struct {
	Name string
	// Price is the USD price per organization per month, or "" for Scale,
	// which has no self-serve price.
	Price string
	// ConcurrentWork is the number of live claims the organization may hold
	// at once, or 0 for Scale's custom allowance.
	ConcurrentWork int
	Summary        string
	HostedArtifact bool
}

var Plans = []Plan{
	{"Free", "0", 2, "Try Detent on a real repo. No card required.", false},
	{"Starter", "49", 8, "Run several issues or projects side by side.", true},
	{"Team", "99", 20, "Keep a team's backlog moving through review in parallel.", true},
	{"Growth", "249", 50, "Run larger runner fleets across many projects.", true},
	{"Scale", "", 0, "100 concurrent runs or a custom allowance set up with us.", true},
}

// MaxPlanConcurrentWork is the largest self-serve allowance; the pricing page
// draws every plan's capacity on that scale.
const MaxPlanConcurrentWork = 50

// PlanIncludes is what every tier, Free included, gets.
var PlanIncludes = []string{
	"Native execution on runners you enroll",
	"Unlimited projects, members, repositories, and runners",
	"Up to 10,000 open issues per organization",
	"Full web app (Work board, Chat, Activity, Diagnostics, Reports), MCP access, gates, and serialized landing",
}

const (
	PricingAsOf       = "November 16, 2026"
	PricingCatalogDoc = "hosted-allowances.md"
)

// LaneSet is an example board for one kind of work. Lanes are whatever a
// project's detent.yaml declares, each with a role: active lanes dispatch
// agents, holding lanes wait, terminal lanes end the work.
type LaneSet struct {
	Kind  string
	Lanes []string
	// Gate is the index of the holding lane that waits for a person.
	Gate int
}

// LaneSets are illustrations, not shipped templates; the page says so.
var LaneSets = []LaneSet{
	{"Software", []string{"Todo", "In Progress", "Human Review", "Merging", "Done"}, 2},
	{"Video", []string{"Script", "Record", "Edit", "Review", "Published"}, 3},
	{"Office", []string{"Request", "Draft", "Approval", "Filed"}, 2},
}
