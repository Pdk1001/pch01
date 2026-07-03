package main

import (
    "context"
    "fmt"
    "log"
    "github.com/gopcua/opcua"
    "github.com/gopcua/opcua/ua"
)

func main() {
    ctx := context.Background()
    client, _ := opcua.NewClient("opc.tcp://10.109.10.8:49320", opcua.SecurityMode(ua.MessageSecurityModeNone))
    client.Connect(ctx)
    defer client.Close(ctx)

    nodes := []string{
        "ns=2;s=HMPS.HMPS._System._Enabled",
        "ns=2;s=HMPS.HMPS._System._Error",
        "ns=2;s=HMPS.HMPS._System._NoError",
        "ns=2;s=HMPS.HMPS._System._SecondsInError",
        "ns=2;s=HMPS.HMPS._System._FailedConnection",
        "ns=2;s=HMPS.HMPS.Global.Cycle_Stopped",
        "ns=2;s=HMPS.HMPS.Global.Cycle_Running",
    }
    req := &ua.ReadRequest{TimestampsToReturn: ua.TimestampsToReturnNeither}
    for _, n := range nodes {
        nid, _ := ua.ParseNodeID(n)
        req.NodesToRead = append(req.NodesToRead, &ua.ReadValueID{NodeID: nid, AttributeID: ua.AttributeIDValue})
    }
    resp, err := client.Read(ctx, req)
    if err != nil { log.Fatal(err) }
    for i, r := range resp.Results {
        fmt.Printf("%-60s  status=%-10v  value=%v\n", nodes[i], r.Status, r.Value)
    }
}
