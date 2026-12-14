# Cato Networks Go Client SDK

This client is built to support the Cato Networks GraphQL API as outlined here:

https://www.catonetworks.com/platform/cato-api/

### Installation

```bash
go get github.com/catonetworks/cato-go-sdk@v1.0.0
```

Requires Go 1.26.11 or newer. See the [1.0.0 changelog](CHANGELOG.md#100---2026-10-14)
for release contents, breaking changes, and migration guidance. The command
above becomes available when the `v1.0.0` tag is published.

### SDK acceptance tests in Jenkins

The `cato-go-sdk-acc` job runs the provider's ten acceptance groups in parallel
in one build, using ten workers rather than a Jenkins matrix. Each group receives
a separate temporary provider workspace, a distinct, randomly assigned account, and its
matching fixture settings. `ACCTEST_FILTER` optionally selects one complete suite
on one pool account, using a suite name such as `if_rule` or a path such as
`internal/acctests/if_rule`. An unknown suite fails before tests start.

Create a Jenkins **Secret file** credential named `cato-acctest-config`. Its JSON
object contains `CATO_BASEURL` (the HTTPS GraphQL endpoint), `TFACC_TEST_SKIP`
(the test-name-to-reason map), and `accounts`. The `accounts` array uses the
provider planner's ten-account format: each record contains `id`, `api_key`,
`test_vars`, and optional `test_env`. Obtain account fixtures from **STA test
account configuration** and keys from **STA test account creds** in the
**open-source development** 1Password vault, matching records by account ID.
Use the provider CI's current `TFACC_TEST_SKIP` variable for skip settings.
Keep this combined file outside Git and limit local file permissions to its owner.

The pipeline installs Python 3 when needed and retains the runner before checking
out `SDK_BRANCH`, so older SDK branches can use the new test setup. The selected
provider branch must include `test_data/acctest_groups.py` and the group-aware
acceptance runner. Each workspace points at the same checked-out SDK through an
absolute module replacement; runner logs, coverage files, and cleanup are isolated
by workspace and account. Failures are collected across all groups and fail the build.
Before starting the ten workers, the runner compiles acceptance packages once
with `-run=^$`, without executing test cases or making API calls. All copies use
`-trimpath` to share that warmed build cache, `-p=1` to limit package compilation,
and `GOMAXPROCS=2`/`GOMEMLIMIT=512MiB` to constrain individual Go processes.
The Jenkins container is limited to two CPUs and 4 GiB of memory, so an overloaded
build cannot consume the agent's entire resources.
API keys are passed through the child process environment and redacted from its
console output. The existing GitHub status reporting is preserved.

Jenkins serializes this job's builds. The accounts are also used by provider
GitHub Actions: coordinate runs to avoid overlapping use of that pool; the
GitHub workflow's concurrency setting does not lock Jenkins.

Offline checks (no live API calls):

```bash
python3 -m unittest discover -s scripts -p 'test_*.py'
CATO_ACCTEST_CONFIG_FILE=/protected/path/pool.json python3 scripts/run_acctest_pool.py --provider ../terraform-provider-cato --check
```

### Client Initialization

UPDATE: as of version 0.2.0, the client instantiation call has changed along with the format of additional HTTP headers passed to the client.

URL: The URL to the Cato Networks GraphQL endpoint (https://api.catonetworks.com/api/v1/graphql2)
Token: Your API access token
HTTP Client: Use either the default HTTP client or leverage more advanced configuration options by passing in a client.

```go
catoClient, _ := cato.New(url, token, accountId, nil, nil)
```

### Client Queries
In this example, we are looking up Entity information regarding Cato Site data from the API. We pass in the EntityID as a string slice ([]string{}) which can leverage multiple EntityIDs.

To read the returned data, we can either leverage a JSON Marshall call to read the JSON directly or perform GetItems()/GetItem() on the elements.

```go
	queryResult, err := catoClient.EntityLookup(ctx, accountId, cato_models.EntityType("site"), nil, nil, nil, nil, entityIds, nil, nil, nil)
	if err != nil {
		fmt.Println("error in EntityLookup: ", err)
		os.Exit(1)
	}

	for _, val := range queryResult.EntityLookup.GetItems() {
		fmt.Println("entity item: ", *val.Entity.Name)
	}

	queryResultJson, err := json.Marshal(queryResult)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(queryResultJson))

```

### Policy Queries
#### Note:  The Policy query has been updated as of 9/17 to support the new Cato Networks WAN query parameters in addition to the previous Internet Firewall parameters. Those who have existing code leveraging a single input parameter to the query will need to ensure that you are using version < 0.2.20

```go

accountId := "12345"
queryIfwPolicy := &cato_models.InternetFirewallPolicyInput{}
queryWanPolicy := &cato_models.WanFirewallPolicyInput{}
queryResult, err := catoClient.Policy(ctx, queryIfwPolicy, queryWanPolicy, accountId)

```

### Client Mutations
Mustations are used in GraphQL to perform a change. This can include a create/update/delete operation. In the example below, we are creating a mostly blank internet firewall rule which is named, "TestRule101". This is set to be inserted as the last rule in the policy to ALLOW any traffic to slashdot.org.

```go
	catoClient, _ := cato.New(url, token, accountId, nil, nil)

	ctx := context.Background()

	position := cato_models.PolicyRulePositionEnum("LAST_IN_POLICY")
	hostRefInput := []*cato_models.HostRefInput{}
	siteRefInput := []*cato_models.SiteRefInput{}
	iprange := []*cato_models.IPAddressRangeInput{}
	globalIpRange := []*cato_models.GlobalIPRangeRefInput{}
	networkInterfaceRefInput := []*cato_models.NetworkInterfaceRefInput{}
	siteNetworkSubnetRefInput := []*cato_models.SiteNetworkSubnetRefInput{}
	floatingSubnetRefInput := []*cato_models.FloatingSubnetRefInput{}
	userRefInput := []*cato_models.UserRefInput{}
	usersGroupRefInput := []*cato_models.UsersGroupRefInput{}
	groupRefInput := []*cato_models.GroupRefInput{}
	systemGroupRefInput := []*cato_models.SystemGroupRefInput{}

	connectionOrigin := cato_models.ConnectionOriginEnum("ANY")
	actionEnum := cato_models.InternetFirewallActionEnum("ALLOW")

	domainList := []string{"slashdot.org"}
	fqdnList := []string{}

	inputRule := cato_models.InternetFirewallAddRuleInput{
		At: &cato_models.PolicyRulePositionInput{
			Position: &position,
		},
		Rule: &cato_models.InternetFirewallAddRuleDataInput{
			Enabled:     false,
			Name:        "TestRule101",
			Description: "TestRule101",
			Source: &cato_models.InternetFirewallSourceInput{
				IP:                []string{},
				Host:              hostRefInput,
				Site:              siteRefInput,
				Subnet:            []string{},
				IPRange:           iprange,
				GlobalIPRange:     globalIpRange,
				NetworkInterface:  networkInterfaceRefInput,
				SiteNetworkSubnet: siteNetworkSubnetRefInput,
				FloatingSubnet:    floatingSubnetRefInput,
				User:              userRefInput,
				UsersGroup:        usersGroupRefInput,
				Group:             groupRefInput,
				SystemGroup:       systemGroupRefInput,
			},
			ConnectionOrigin: connectionOrigin,
			Country:          []*cato_models.CountryRefInput{},
			Device:           []*cato_models.DeviceProfileRefInput{},
			DeviceOs:         []cato_models.OperatingSystem{},
			Destination: &cato_models.InternetFirewallDestinationInput{
				Application:            []*cato_models.ApplicationRefInput{},
				CustomApp:              []*cato_models.CustomApplicationRefInput{},
				AppCategory:            []*cato_models.ApplicationCategoryRefInput{},
				CustomCategory:         []*cato_models.CustomCategoryRefInput{},
				SanctionedAppsCategory: []*cato_models.SanctionedAppsCategoryRefInput{},
				Country:                []*cato_models.CountryRefInput{},
				Domain:                 domainList,
				Fqdn:                   fqdnList,
				IP:                     []string{},
				Subnet:                 []string{},
				IPRange:                iprange,
				GlobalIPRange:          globalIpRange,
				RemoteAsn:              []string{},
			},
			Service: &cato_models.InternetFirewallServiceTypeInput{},
			Action:  actionEnum,
			Schedule: &cato_models.PolicyScheduleInput{
				ActiveOn: "ALWAYS",
			},
			Tracking: &cato_models.PolicyTrackingInput{
				Event: &cato_models.PolicyRuleTrackingEventInput{
					Enabled: true,
				},
				Alert: &cato_models.PolicyRuleTrackingAlertInput{
					Enabled:           false,
					Frequency:         "DAILY",
					SubscriptionGroup: []*cato_models.SubscriptionGroupRefInput{},
					MailingList:       []*cato_models.SubscriptionMailingListRefInput{},
					Webhook:           []*cato_models.SubscriptionWebhookRefInput{},
				},
			},
		},
	}

	policyChange, err := catoClient.PolicyInternetFirewallAddRule(ctx, inputRule, accountId, nil)

	if err != nil {
		fmt.Println("error: ", err)
		os.Exit(1)
	}
```

### Debugging
- When `TF_API_DUMP_DIR={directory}` environment variable is set, the GraphQL API calls will be recorded in the given directory
- When `TF_LOG=debug` environment variable is set, an 'API Call:' debug message will be logged.

### Fetching the Schema
- there is a `gqlschema` command to simplify downloading the schema from the API introspection.
Usage example
```sh
  # set the API variables
export CATO_ENDPOINT=https://api.cc.sta.catonet.works/api/v1/graphql2
export CATO_TOKEN=xxx

  # fetch the schema, convert it to GraphQL SDL format
go run ./cmd/gqlschema/ fetch --convert -o new-cato_api.graphqls
```

### GraphQL operations

The neighboring `cato-cli` checkout is the source of truth for GraphQL
operation documents. The importer validates and copies
`queryPayloads/*.txt` into `sources/*.gql`; typed methods, response types, and
document constants are generated from those SDK sources. Do not edit
`client.go` or `models/models.go` directly.

To migrate newly generated operations from a neighboring `cato-cli` checkout:

```sh
make operations-import CLI_ROOT=../cato-cli
```

The importer parses and validates every CLI operation against
`cato_api.graphqls`. Operations match by semantic path. For matches, the
importer preserves the stable SDK operation name, existing variable order, and
response aliases while accepting validated selection changes. New variables
are appended deterministically. New documents receive a non-colliding stable
name when their CLI name conflicts with an SDK-only operation or handwritten
helper. Files are installed only after the complete candidate set validates.
`operations/manifest.json` records the exact CLI commit SHA, mapping, ordered
variables, and source hashes.

To import CLI operations and regenerate and verify the SDK in one step:

```sh
make operations-sync CLI_ROOT=../cato-cli
```

Operation-count checks are opt-in. `operations-sync` discovers the current
count from the CLI; pin one explicitly with `EXPECTED_OPERATIONS=<count>` when
needed.

The schema-update CI job accepts only the exact 40-character CLI PR commit SHA,
checks out and verifies that commit, sets `CLI_ROOT` and `CLI_COMMIT_SHA`, and
runs this same sync script before generating the SDK. If the CLI PR advances,
rerun from its new commit. The generated SDK PR records the CLI PR and commit
dependency and must not merge or tag before that commit reaches CLI `main`.

Operations affected by response-field filtering provide a `Filtered` method,
for example `HardwareManagementFiltered` and `SiteGeneralDetailsFiltered`.
These methods use the CLI selections that omit rollout response fields.
`CopilotFiltered` also omits the retired `getAccountAgentScope` selection.
The original methods also use these rollout-safe selections. Existing callers
do not need to switch to a `Filtered` method. Original operation names, account
scoping, response types, getters, and input signatures remain unchanged. Fields
omitted from a response have their Go zero values; they do not prove a feature
is disabled on the account.

The `retain_copilot_account_agent_scope.patch` schema patch retains the retired
Copilot scope types and fields needed to regenerate the published API. It does
not restore server support for `CopilotUpdateAccountAgentScope`; callers of
that legacy mutation still receive the server response.

The checked-in `*.legacy.gql` documents retain the released Go types during
generation only. `make generate` then runs `gqlops filter-client` to replace the
original request documents with the safe selections and remove unused request
variables. It preserves the optional `HardwareManagement` distribution argument
for source compatibility but does not send it. Use `make generate` rather than
running `gqlgenc` directly; `make generate-check` verifies both generation steps.
Filtering happens before requests are sent, including mutations; it does not
retry failed mutations or detect rollout status at runtime.

Before generation, validate operation names, semantic keys, schema
compatibility, file paths, and manifest coverage:

```sh
make operations-check
make generate
make generate-check
```

### Examples

`Hardware(ctx, accountID, searchInput)` retains its inventory-query signature.
Use `HardwareEstimateShippingCost(ctx, accountID, input)` when requesting a
shipping estimate; ordinary inventory reads do not require shipment inputs.

Additional examples can be found in the [examples](examples/) folder.
