// Command backend is the server for the "Codefly Base" solution.
//
// Everything a solution needs identically is the solution runtime's: it
// presents what this solution is, answers the health probe the endpoint
// declares, serves the page's calls, and relays the page's module calls to
// the authority's hop AS THE VIEWER, where each module authorizes the call.
//
// What is left here is this solution's own composition: what it is (below),
// which routes it serves itself (operations.go), and which module operations
// its page may call (consumes.go).
package main

import (
	"context"
	_ "embed"
	"log"

	solution "github.com/codefly-dev/solution-runtime-go"
)

// The runtime and the CLI read ONE declared frontend block: the runtime serves
// it at /.well-known/solution.json and the CLI delivers it in the presence
// document it signs. Keeping it beside this service — and embedding it rather
// than restating it — is what keeps the served manifest and the signed
// presence from becoming two files that disagree.
//
//go:embed solution.frontend.codefly.yaml
var frontendDeclaration []byte

// solutionID is this solution's ONE name: the id the host's presence document
// names it by, the alias the authority's edge routes it at (/v1/codefly-base),
// the principal the authority issues to, and the Codefly module name.
const solutionID = "codefly-base"

// manifest is what this solution is.
//
// Capabilities are the feature ids the host's capability handshake reports
// (/.well-known/capabilities). Name one per thing this solution can actually
// do — "documents.read" once its page reads the document store, "read-only"
// when it writes nothing anywhere — and nothing it cannot: a host lists a
// solution by what it claims here.
var manifest = solution.Manifest{
	ID:       solutionID,
	Contract: solutionID,
	Frontend: frontendDeclaration,
}

func main() {
	// A composition that names no authority is refused at boot, by name:
	// there is no other way from here to a module.
	if err := server().Serve(); err != nil {
		log.Fatal(err)
	}
}

// server is this solution on the authority interface: the routes it serves
// itself, and the modules it consumes relayed by the runtime's passthrough.
//
// ONE declaration both serves the solution and renders its interface document
// (openapi.go), so a route cannot be served without publishing the policy a
// call to it must hold, nor published without being served.
//
// ServeMCP is this solution's own MCP endpoint, POST /v1/codefly-base/mcp: the
// one place an agent client outside the cell is offered this solution's tools.
// It lists exactly the operations that say `MCP: true` (operations.go) and no
// other; register is nil because those are the whole surface. A call must hold
// the policy below to reach the endpoint at all, and the offered operation's
// own policy to run it. Drop the call, and the `MCP: true` beside it, for a
// solution that offers no tool.
func server() *solution.Server {
	return solution.New(manifest).
		Consumes(consumed()...).
		Operations(operations()...).
		OnInstall(install).
		ServeMCP(solutionID, mcpVersion, solution.Requires(solutionID+".page", "read"), nil)
}

// install is the step a host runs when an organization installs this solution.
// The installation becomes active only once it returns nil, and the runtime
// refuses an installation of a solution that declares no step, so this is here
// even while there is nothing to set up.
//
// Create here what an organization needs before its people arrive. It must
// converge: the host retries it, and another replica may run it for the same
// installation. Return solution.RefuseInstall for a reason the administrator
// should read. It is given no module access: the installation is not active
// yet.
func install(context.Context, solution.Installation) error { return nil }

// mcpVersion is what this solution's MCP server tells a client it is. A client
// caches the tool list against it, so move it when a tool is added, renamed or
// removed.
const mcpVersion = "v0.1.0"
