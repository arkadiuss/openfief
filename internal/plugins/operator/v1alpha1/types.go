package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// Condition types on a Plugin's status.
const (
	// ConditionReady is True when the plugin's workload is applied and its
	// Deployment is available.
	ConditionReady = "Ready"
	// ConditionUpToDate is True when the version the Plugin asks for is the
	// one that runs, and False with the reason while it isn't, while an
	// earlier version may stay Ready (D-308). It is about the generation in
	// its observedGeneration; before the operator's first answer it is
	// absent, which reads as Unknown.
	ConditionUpToDate = "UpToDate"
	// ConditionApprovalRequired is True when the Plugin requests permissions
	// its PluginGrant does not approve; status.pendingApproval lists them.
	ConditionApprovalRequired = "ApprovalRequired"
	// ConditionSignatureVerified reports the cosign verification of the
	// Plugin's image (D-17).
	ConditionSignatureVerified = "SignatureVerified"
	// ConditionValid, on a PluginGrant, is True when the grant is well-formed.
	ConditionValid = "Valid"
	// ConditionCABundleMissing is True when the Plugin expects an extra CA
	// bundle (spec.extraCa) and no checksum is stamped for it
	// (spec.caBundleSha256); False when one is. It is read from the spec
	// alone, never from the Secret, is absent when no bundle is expected,
	// and never keeps the plugin from running.
	ConditionCABundleMissing = "CABundleMissing"
)

// Plugin is what a plugin's vendor requests: a digest-pinned image, a
// manifest of permissions and a config (D-13, D-16). The operator runs it
// only with what its PluginGrant of the same name approves.
//
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories=openfief
// +kubebuilder:validation:XValidation:rule="self.metadata.name.size() <= 56 && self.metadata.name.matches('^[a-z][a-z0-9]*(-[a-z0-9]+)*$')",message="name must be a lower-case DNS label of at most 56 characters that starts with a letter and has no two hyphens in a row, which separate an instance from a Secret role (D-89)"
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Up to date",type=string,JSONPath=`.status.conditions[?(@.type=="UpToDate")].status`
// +kubebuilder:printcolumn:name="Approval required",type=string,JSONPath=`.status.conditions[?(@.type=="ApprovalRequired")].status`
// +kubebuilder:printcolumn:name="Signature",type=string,JSONPath=`.status.conditions[?(@.type=="SignatureVerified")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
type Plugin struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PluginSpec   `json:"spec"`
	Status PluginStatus `json:"status,omitempty"`
}

// PluginSpec is one version of a plugin.
type PluginSpec struct {
	// Image is the plugin's container image, pinned by digest:
	// repository@sha256:<64 hex digits>. Tags are refused (D-17).
	// +kubebuilder:validation:MaxLength=320
	// +kubebuilder:validation:Pattern=`^[^@]+@sha256:[0-9a-f]{64}$`
	Image string `json:"image"`

	// Manifest is what the plugin requests.
	Manifest Manifest `json:"manifest"`

	// Config is the plugin's configuration, a JSON object checked against the
	// config schema of the image's signed manifest. It must not hold credentials: those belong in
	// Secrets (D-29).
	// +optional
	// +kubebuilder:validation:Type=object
	// +kubebuilder:pruning:PreserveUnknownFields
	Config *runtime.RawExtension `json:"config,omitempty"`

	// ClusterService is the in-cluster service the owner picked at install
	// for a manifest that asks for one (D-74). The plugin reaches it
	// directly at its ClusterIP, not through the egress proxy.
	// +optional
	ClusterService *ClusterServiceRef `json:"clusterService,omitempty"`

	// ExtraCA says the owner expects an extra CA bundle for this instance,
	// such as for an endpoint whose certificate a private CA signs. Only
	// then does the operator mount the Secret <instance>--ca-bundle, which
	// the manifest must ask for as role ca-bundle, and report in the
	// CABundleMissing condition whether a bundle's checksum is stamped.
	// +optional
	ExtraCA bool `json:"extraCa,omitempty"`

	// CABundleSHA256 is the hex SHA-256 of the CA bundle Secret's ca.crt,
	// which `openfief plugin ca-bundle set` computes and stamps. The
	// operator never reads the Secret: it copies this to the pod template,
	// so a new stamp restarts the plugin. The owner keeps it in step with
	// the Secret; a mismatch shows only as the plugin's TLS failures.
	// +optional
	// +kubebuilder:validation:Pattern=`^[0-9a-f]{64}$`
	CABundleSHA256 string `json:"caBundleSha256,omitempty"`
}

// ClusterServiceRef names a Service port in another namespace than
// openfief (D-74).
type ClusterServiceRef struct {
	// Namespace is the Service's namespace; never openfief.
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z]([-a-z0-9]*[a-z0-9])?$`
	Namespace string `json:"namespace"`
	// Service is the Service's name.
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z]([-a-z0-9]*[a-z0-9])?$`
	Service string `json:"service"`
	// Port is the Service port the plugin dials.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port"`
}

// ClusterServiceRequest is a manifest's request for one in-cluster service
// that the owner picks at install (D-74).
type ClusterServiceRequest struct {
	// Description says what the service is for, such as "the owner's
	// Ghostfolio"; the CLI shows it when it asks for the service.
	// +optional
	// +kubebuilder:validation:MaxLength=200
	Description string `json:"description,omitempty"`
}

// Manifest is what a plugin declares (D-11).
type Manifest struct {
	// Capabilities are what the plugin acts as.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:items:Enum=connector;view;model-provider;agent
	// +listType=set
	Capabilities []string `json:"capabilities"`

	// Egress lists the hosts the plugin reaches through the egress proxy, as
	// "host" (port 443) or "host:port". Never IP addresses or wildcards.
	// +optional
	// +kubebuilder:validation:MaxItems=64
	// +kubebuilder:validation:items:MaxLength=259
	// +listType=set
	Egress []string `json:"egress,omitempty"`

	// Secrets lists, by role, the Kubernetes Secrets the plugin needs
	// mounted read-only. Each instance mounts the Secret named
	// <instance>--<role> in the openfief namespace, so two instances never
	// share one (D-89). The owner creates them (D-29).
	// +optional
	// +kubebuilder:validation:MaxItems=32
	// +listType=map
	// +listMapKey=role
	Secrets []SecretMount `json:"secrets,omitempty"`

	// DataTiers lists the classes of data the plugin asks to see.
	// +optional
	// +kubebuilder:validation:MaxItems=32
	// +kubebuilder:validation:items:MaxLength=32
	// +listType=set
	DataTiers []string `json:"dataTiers,omitempty"`

	// ConfigSchema repeats the JSON Schema of the image's signed manifest.
	// It need not be here: the operator reads the signed one, and refuses a
	// copy that differs from it (D-308).
	// +optional
	// +kubebuilder:validation:Type=object
	// +kubebuilder:pruning:PreserveUnknownFields
	ConfigSchema *runtime.RawExtension `json:"configSchema,omitempty"`

	// BrowserPath is the path prefix a view plugin serves to browsers: the
	// core, the only entry point for browsers, proxies it to the plugin
	// (D-81). "/" means every path the core doesn't serve itself.
	// +optional
	// +kubebuilder:validation:MaxLength=256
	// +kubebuilder:validation:Pattern=`^/[-a-z0-9_./]*$`
	BrowserPath string `json:"browserPath,omitempty"`

	// EgressFromConfig names top-level config fields whose https URL's host
	// the plugin reaches through the egress proxy, instead of a fixed host
	// (D-75).
	// +optional
	// +kubebuilder:validation:MaxItems=8
	// +kubebuilder:validation:items:MaxLength=64
	// +listType=set
	EgressFromConfig []string `json:"egressFromConfig,omitempty"`

	// ClusterService, when set, asks for one in-cluster service that the
	// owner picks at install (D-74).
	// +optional
	ClusterService *ClusterServiceRequest `json:"clusterService,omitempty"`

	// CrossCheckPrices declares that a connector sends cross-check prices,
	// which the core stores only from a connector that declares it (D-112).
	// +optional
	CrossCheckPrices bool `json:"crossCheckPrices,omitempty"`

	// StatementFiles declares that a connector takes statement files the
	// owner uploads (D-109).
	// +optional
	StatementFiles bool `json:"statementFiles,omitempty"`

	// MarketData declares a market-data connector, which each sync tells
	// the instruments the owner holds and the model portfolio's targets
	// (D-93). The PluginGrant approves it (D-123).
	// +optional
	MarketData bool `json:"marketData,omitempty"`

	// FiefInstruments declares that a market-data connector is also told the
	// instruments the owner's fiefs may trade (D-93). The PluginGrant
	// approves it on its own (D-123).
	// +optional
	FiefInstruments bool `json:"fiefInstruments,omitempty"`

	// BondTerms declares that a connector delivers treasury bond series
	// terms. The PluginGrant approves it (D-179).
	// +optional
	BondTerms bool `json:"bondTerms,omitempty"`

	// IndexLevels declares that a connector delivers market index levels.
	// The PluginGrant approves it (D-179).
	// +optional
	IndexLevels bool `json:"indexLevels,omitempty"`

	// IndexReadings declares that a connector delivers the index readings
	// bond terms depend on, such as CPI and the NBP reference rate. The
	// PluginGrant approves it (D-186).
	// +optional
	IndexReadings bool `json:"indexReadings,omitempty"`

	// Institutions are the institutions a connector books for, such as
	// ibkr: the core refuses a delivery that names any other (D-182).
	// +optional
	// +kubebuilder:validation:MaxItems=16
	// +kubebuilder:validation:items:MaxLength=63
	// +kubebuilder:validation:items:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +listType=set
	Institutions []string `json:"institutions,omitempty"`
}

// SecretMount asks for the instance's Secret of one role to be mounted
// read-only at MountPath.
type SecretMount struct {
	// Role names the Secret's purpose, such as flex-token; the instance's
	// Secret is <instance>--<role>, so a role has no two hyphens in a row
	// (D-89).
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z0-9]+(-[a-z0-9]+)*$`
	Role string `json:"role"`
	// MountPath is an absolute path outside /var/run/secrets.
	// +kubebuilder:validation:MinLength=2
	// +kubebuilder:validation:MaxLength=1024
	MountPath string `json:"mountPath"`
	// Optional lets the plugin run while the Secret doesn't exist, such as
	// the extra CA bundle a connector trusts only when the owner creates
	// one.
	// +optional
	Optional bool `json:"optional,omitempty"`
}

// Permissions is a set of plugin permissions: what a PluginGrant approves,
// what a plugin runs with, or what still waits for approval.
type Permissions struct {
	// Capabilities are what the plugin may act as.
	// +optional
	// +kubebuilder:validation:items:Enum=connector;view;model-provider;agent
	// +listType=set
	Capabilities []string `json:"capabilities,omitempty"`
	// Egress lists hosts as "host" (port 443) or "host:port".
	// +optional
	// +kubebuilder:validation:MaxItems=64
	// +kubebuilder:validation:items:MaxLength=259
	// +listType=set
	Egress []string `json:"egress,omitempty"`
	// Secrets lists Secret names: <instance>--<role> for each role the
	// plugin's manifest names (D-89).
	// +optional
	// +kubebuilder:validation:MaxItems=32
	// +kubebuilder:validation:items:MaxLength=253
	// +listType=set
	Secrets []string `json:"secrets,omitempty"`
	// DataTiers lists data tier names.
	// +optional
	// +kubebuilder:validation:MaxItems=32
	// +kubebuilder:validation:items:MaxLength=32
	// +listType=set
	DataTiers []string `json:"dataTiers,omitempty"`
	// BrowserPaths lists path prefixes a view plugin serves to browsers
	// through the core (D-81).
	// +optional
	// +kubebuilder:validation:MaxItems=8
	// +kubebuilder:validation:items:MaxLength=256
	// +listType=set
	BrowserPaths []string `json:"browserPaths,omitempty"`
	// ClusterServices lists the in-cluster service a plugin reaches
	// directly, outside the egress proxy (D-74): at most one.
	// +optional
	// +kubebuilder:validation:MaxItems=1
	// +listType=atomic
	ClusterServices []ClusterServiceRef `json:"clusterServices,omitempty"`
	// MarketData lets a market-data connector receive, on each sync, the
	// instruments the owner holds and the model portfolio's targets
	// (D-93, D-123).
	// +optional
	MarketData bool `json:"marketData,omitempty"`
	// FiefInstruments lets a market-data connector also receive the
	// instruments fiefs may trade; it means nothing without MarketData
	// (D-93, D-123).
	// +optional
	FiefInstruments bool `json:"fiefInstruments,omitempty"`
	// BondTerms lets a connector deliver treasury bond series terms, which
	// the core stores only when this approves it (D-179).
	// +optional
	BondTerms bool `json:"bondTerms,omitempty"`
	// IndexLevels lets a connector deliver market index levels, which the
	// core stores only when this approves it (D-179).
	// +optional
	IndexLevels bool `json:"indexLevels,omitempty"`
	// IndexReadings lets a connector deliver the index readings bond terms
	// depend on, such as CPI and the NBP reference rate, which the core
	// stores only when this approves it (D-186).
	// +optional
	IndexReadings bool `json:"indexReadings,omitempty"`
	// Institutions are the institutions a connector books for, such as
	// ibkr; the core accepts a delivery only for an institution both the
	// signed manifest and the PluginGrant name (D-185). A PluginGrant
	// without this field, or with an empty list, approves none.
	// +optional
	// +kubebuilder:validation:MaxItems=16
	// +kubebuilder:validation:items:MaxLength=63
	// +kubebuilder:validation:items:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +listType=set
	Institutions *[]string `json:"institutions,omitempty"`
}

// PluginStatus is what the operator observed and did.
type PluginStatus struct {
	// ObservedGeneration is the spec generation the status describes.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Conditions are Ready, ApprovalRequired and SignatureVerified.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// Deployed is the plugin version that runs now; absent when nothing runs,
	// and from before another image replaces the one that runs until a pod of
	// the new one is made. It is the version kept while an upgrade waits for
	// approval.
	// +optional
	Deployed *PluginSpec `json:"deployed,omitempty"`

	// LastDeployed is the version that ran last, while another image starts or
	// nothing runs for a reason that may pass on its own, so that an upgrade
	// that waits for its approval doesn't keep it from running again. It says
	// nothing about what runs now. Absent otherwise.
	// +optional
	LastDeployed *PluginSpec `json:"lastDeployed,omitempty"`

	// Effective is what the running version is allowed: only what it
	// requests and the PluginGrant approves (D-16). Its egress hosts are the
	// plugin's egress allow-list. It is there also while another image starts.
	// Absent when nothing runs.
	// +optional
	Effective *Permissions `json:"effective,omitempty"`

	// PendingApproval is what spec requests and the PluginGrant does not
	// approve. The owner approves it by adding it to the PluginGrant.
	// +optional
	PendingApproval *Permissions `json:"pendingApproval,omitempty"`

	// Signature says who signed spec.image and how far that is trusted
	// (D-45, D-56), while the SignatureVerified condition is True; absent
	// otherwise. The condition's reason tells verified from only signed;
	// this also names the signer and its kind, for the UI to show.
	// +optional
	Signature *SignatureStatus `json:"signature,omitempty"`

	// UntrustedSigners names the signers of spec.image's valid signatures
	// while the SignatureVerified condition is False with reason
	// UntrustedSigner, none of whom the operator trusts (D-169): a keyless
	// signer as its certificate's subject and issuer, a key as "public key
	// sha256:" and its fingerprint. The owner trusts one by adding it to the
	// trusted signers (D-45), or recognises a forgery. Absent otherwise.
	// +optional
	// +kubebuilder:validation:MaxItems=32
	// +kubebuilder:validation:items:MaxLength=1024
	UntrustedSigners []string `json:"untrustedSigners,omitempty"`
}

// SignatureStatus is the trusted signature on a plugin's image.
type SignatureStatus struct {
	// Trust is Verified when the catalog pins the image to the publisher
	// that signed it (D-44), Unverified when another trusted signer did.
	// +kubebuilder:validation:Enum=Verified;Unverified
	Trust string `json:"trust"`
	// SignerKind is the kind of trusted signer (D-45).
	// +kubebuilder:validation:Enum=OpenFiefCI;Publisher;Owner
	SignerKind string `json:"signerKind"`
	// Signer is the trusted signer's name: openfief-ci, a catalog
	// publisher's or one the owner added.
	// +kubebuilder:validation:MaxLength=253
	Signer string `json:"signer"`
}

// PluginList is a list of Plugins.
//
// +kubebuilder:object:root=true
type PluginList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []Plugin `json:"items"`
}

// PluginGrant is what the owner approved for the Plugin of the same name
// (D-16). The operator enforces only what both hold.
//
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories=openfief
// +kubebuilder:validation:XValidation:rule="self.metadata.name.size() <= 56 && self.metadata.name.matches('^[a-z][a-z0-9]*(-[a-z0-9]+)*$')",message="name must be the plugin's name"
// +kubebuilder:printcolumn:name="Valid",type=string,JSONPath=`.status.conditions[?(@.type=="Valid")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
type PluginGrant struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec is the approved permissions.
	Spec   Permissions       `json:"spec"`
	Status PluginGrantStatus `json:"status,omitempty"`
}

// PluginGrantStatus says whether the grant is well-formed.
type PluginGrantStatus struct {
	// ObservedGeneration is the spec generation the status describes.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Conditions holds Valid.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// PluginGrantList is a list of PluginGrants.
//
// +kubebuilder:object:root=true
type PluginGrantList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []PluginGrant `json:"items"`
}
