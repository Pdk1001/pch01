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

    nodes := map[string]string{
        "_Enabled":          "ns=2;s=HMPS.HMPS._System._Enabled",
        "_Error":            "ns=2;s=HMPS.HMPS._System._Error",
        "_NoError":          "ns=2;s=HMPS.HMPS._System._NoError",
        "_SecondsInError":   "ns=2;s=HMPS.HMPS._System._SecondsInError",
        "_FailedConnection": "ns=2;s=HMPS.HMPS._System._FailedConnection",
    }

    for name, nodeStr := range nodes {
        nid, _ := ua.ParseNodeID(nodeStr)
        req := &ua.ReadRequest{
            TimestampsToReturn: ua.TimestampsToReturnServer,
            NodesToRead: []*ua.ReadValueID{{NodeID: nid, AttributeID: ua.AttributeIDValue}},
        }
        resp, err := client.Read(ctx, req)
        if err != nil {
            log.Printf("%s: read error: %v", name, err)
            continue
        }
        r := resp.Results[0]
        var val interface{}
        if r.Value != nil {
            val = r.Value.Value()
        }
        fmt.Printf("%-22s  status=%v  value=%v\n", name, r.Status, val)
    }
}
