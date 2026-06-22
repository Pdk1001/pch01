// opc_browser — read-only OPC UA node browser.
// Lists all tags under a given node path on TopServer 6.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/id"
	"github.com/gopcua/opcua/ua"
)

func main() {
	endpoint := flag.String("endpoint", "opc.tcp://10.109.10.8:49320", "OPC UA server endpoint")
	node     := flag.String("node", "ns=2;s=Filler_820.Device1.Global", "Root node ID to browse from")
	filter   := flag.String("filter", "", "Optional substring filter on tag name (case-insensitive)")
	flag.Parse()

	ctx := context.Background()

	client, err := opcua.NewClient(*endpoint, opcua.SecurityMode(ua.MessageSecurityModeNone))
	if err != nil {
		log.Fatalf("NewClient: %v", err)
	}
	if err := client.Connect(ctx); err != nil {
		log.Fatalf("Connect: %v", err)
	}
	defer client.Close(ctx)
	log.Printf("Connected to %s", *endpoint)
	log.Printf("Browsing: %s  (filter: %q)\n", *node, *filter)
	fmt.Println()

	rootID, err := ua.ParseNodeID(*node)
	if err != nil {
		log.Fatalf("ParseNodeID: %v", err)
	}

	count := browse(ctx, client, rootID, *filter, 0)
	fmt.Printf("\n--- Total: %d tags ---\n", count)
}

func browse(ctx context.Context, client *opcua.Client, nodeID *ua.NodeID, filter string, depth int) int {
	req := &ua.BrowseRequest{
		RequestedMaxReferencesPerNode: 0,
		NodesToBrowse: []*ua.BrowseDescription{
			{
				NodeID:          nodeID,
				BrowseDirection: ua.BrowseDirectionForward,
				ReferenceTypeID: ua.NewNumericNodeID(0, id.HierarchicalReferences),
				IncludeSubtypes: true,
				NodeClassMask:   uint32(ua.NodeClassVariable | ua.NodeClassObject),
				ResultMask:      uint32(ua.BrowseResultMaskAll),
			},
		},
	}

	resp, err := client.Browse(ctx, req)
	if err != nil || resp == nil || len(resp.Results) == 0 {
		return 0
	}

	count := 0
	indent := strings.Repeat("  ", depth)

	for _, ref := range resp.Results[0].References {
		name := ref.BrowseName.Name
		nodeClass := ref.NodeClass

		if nodeClass == ua.NodeClassVariable {
			if filter == "" || strings.Contains(strings.ToLower(name), strings.ToLower(filter)) {
				fmt.Printf("%s[VAR] %s  (NodeID: %s)\n", indent, name, ref.NodeID.NodeID)
				count++
			}
		} else if nodeClass == ua.NodeClassObject {
			fmt.Printf("%s[OBJ] %s\n", indent, name)
			count += browse(ctx, client, ref.NodeID.NodeID, filter, depth+1)
		}
	}
	return count
}
