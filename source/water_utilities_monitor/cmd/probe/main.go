package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/danomagnum/gologix"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "-list" {
		listWaterTags("10.109.99.124")
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "-read" {
		readKSWater("10.109.99.124")
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "-pv" {
		readNamed("10.109.99.124", []string{
			"vy21007_waterqty_actual.PV",
			"vy21007_waterqty_actual.SP",
			"vy21012_waterqty_actual.PV",
			"vy21012_waterqty_actual.SP",
			"program:recipes.water_weight.PV",
			"program:recipes.water_weight.SP",
			"ks_water",
			"ks_water_usage",
		})
		return
	}
	ip := "10.109.99.100"
	client := gologix.NewClient(ip)
	client.SocketTimeout = 5 * time.Second
	if err := client.Connect(); err != nil {
		fmt.Println("connect failed:", err)
		return
	}
	defer client.Disconnect()

	type item struct {
		name string
		dest any
		show func() string
	}

	var pulse, backup bool
	var m1, m2, m3, g1, g2 int32
	var m1pre, m2pre, m3pre, g1pre, g2pre int32
	var mixerTotal, mixerUsage, gravyAccum, gravyUsage int32
	var m1act, m2act, m3act, g1act, g2act float32
	var m1start, m2start, m3start, g1start, g2start bool

	items := []item{
		{"Main_Line_Water_Pulse", &pulse, func() string { return fmt.Sprint(pulse) }},
		{"BackUp_Gravy_Pulse", &backup, func() string { return fmt.Sprint(backup) }},
		{"Mixer1_Water_CNT.ACC", &m1, func() string { return fmt.Sprint(m1) }},
		{"Mixer2_Water_CNT.ACC", &m2, func() string { return fmt.Sprint(m2) }},
		{"Mixer3_Water_CNT.ACC", &m3, func() string { return fmt.Sprint(m3) }},
		{"Mixer1_Water_CNT.PRE", &m1pre, func() string { return fmt.Sprint(m1pre) }},
		{"Mixer2_Water_CNT.PRE", &m2pre, func() string { return fmt.Sprint(m2pre) }},
		{"Mixer3_Water_CNT.PRE", &m3pre, func() string { return fmt.Sprint(m3pre) }},
		{"GravyTnk1_Water_CNT.ACC", &g1, func() string { return fmt.Sprint(g1) }},
		{"GravyTnk2_Water_CNT.ACC", &g2, func() string { return fmt.Sprint(g2) }},
		{"GravyTnk1_Water_CNT.PRE", &g1pre, func() string { return fmt.Sprint(g1pre) }},
		{"GravyTnk2_Water_CNT.PRE", &g2pre, func() string { return fmt.Sprint(g2pre) }},
		{"MixerWaterTotal", &mixerTotal, func() string { return fmt.Sprint(mixerTotal) }},
		{"MixerWaterUsage", &mixerUsage, func() string { return fmt.Sprint(mixerUsage) }},
		{"GravyWaterAccum", &gravyAccum, func() string { return fmt.Sprint(gravyAccum) }},
		{"GravyWaterUsage", &gravyUsage, func() string { return fmt.Sprint(gravyUsage) }},
		{"ABK02_MN02_Mixer1_Water_Dosing.Actual", &m1act, func() string { return fmt.Sprint(m1act) }},
		{"ABK02_MN02_Mixer2_Water_Dosing.Actual", &m2act, func() string { return fmt.Sprint(m2act) }},
		{"ABK02_MN02_Mixer3_Water_Dosing.Actual", &m3act, func() string { return fmt.Sprint(m3act) }},
		{"ABK02_MN02_GravyTnk1_Dosing.Actual", &g1act, func() string { return fmt.Sprint(g1act) }},
		{"ABK02_MN02_GravyTnk2_Dosing.Actual", &g2act, func() string { return fmt.Sprint(g2act) }},
		{"ABK02_MN02_Mixer1_Water_Dosing.Start", &m1start, func() string { return fmt.Sprint(m1start) }},
		{"ABK02_MN02_Mixer2_Water_Dosing.Start", &m2start, func() string { return fmt.Sprint(m2start) }},
		{"ABK02_MN02_Mixer3_Water_Dosing.Start", &m3start, func() string { return fmt.Sprint(m3start) }},
		{"ABK02_MN02_GravyTnk1_Dosing.Start", &g1start, func() string { return fmt.Sprint(g1start) }},
		{"ABK02_MN02_GravyTnk2_Dosing.Start", &g2start, func() string { return fmt.Sprint(g2start) }},
	}

	fmt.Println("tag\tvalue")
	for _, it := range items {
		if err := client.Read(it.name, it.dest); err != nil {
			fmt.Printf("%s\tREAD ERROR: %v\n", it.name, err)
			continue
		}
		fmt.Printf("%s\t%s\n", it.name, it.show())
	}
}

func listWaterTags(ip string) {
	client := gologix.NewClient(ip)
	client.SocketTimeout = 8 * time.Second
	if err := client.Connect(); err != nil {
		fmt.Println("connect failed:", err)
		return
	}
	defer client.Disconnect()
	fmt.Println("connected", ip)
	if err := client.ListAllTags(0); err != nil {
		fmt.Println("list failed:", err)
		return
	}
	needles := []string{"WATER", "MIX", "PULSE", "QTY", "21007", "21012", "21019", "POTABLE", "FLOW"}
	count := 0
	for name := range client.KnownTags {
		upper := strings.ToUpper(name)
		for _, needle := range needles {
			if strings.Contains(upper, needle) {
				fmt.Println(name)
				count++
				break
			}
		}
	}
	fmt.Printf("matched %d of %d tags\n", count, len(client.KnownTags))
}

func readKSWater(ip string) {
	names := []string{
		"vy21007_pulses",
		"vy21007_pulses_counter",
		"vy21007_test_pulses_counter",
		"vy21007_waterqty_actual",
		"vy21007_waterqty_actual_sp",
		"vy21007_waterqty_target",
		"vy21007_rest_water_value",
		"vy21012_pulses",
		"vy21012_pulses_counter",
		"vy21012_waterqty_actual",
		"vy21012_waterqty_target",
		"vy21012_rest_water_value",
		"ks_water",
		"ks_water_usage",
		"water_total_weight",
		"finalizewater",
		"watersp_1",
		"kswaterons",
		"waterlog_1",
		"waterlog_2",
		"my_pulses",
		"cutting_unit_meter_pulses",
		"cutting_unit_meter_pulses_cnt",
		"pump21019_running",
		"vy21007_open",
		"vy21012_open",
	}
	client := gologix.NewClient(ip)
	client.SocketTimeout = 8 * time.Second
	if err := client.Connect(); err != nil {
		fmt.Println("connect failed:", err)
		return
	}
	defer client.Disconnect()
	if err := client.ListAllTags(0); err != nil {
		fmt.Println("list failed:", err)
		return
	}
	fmt.Println("tag\ttype\tdim\tsample1\tsample2")
	for _, name := range names {
		tag, actual, ok := findTag(client, name)
		if !ok {
			fmt.Printf("%s\tNOT FOUND\n", name)
			continue
		}
		a := readValue(client, actual, tag.Info.Type)
		time.Sleep(1500 * time.Millisecond)
		b := readValue(client, actual, tag.Info.Type)
		fmt.Printf("%s\t%s\t%d\t%s\t%s\n", actual, tag.Info.Type, tag.Info.Dimension1, a, b)
	}
	for _, name := range []string{"vy21007_waterqty_actual", "vy21012_waterqty_actual", "program:recipes.water_weight"} {
		tag, actual, ok := findTag(client, name)
		if !ok {
			fmt.Printf("detail %s NOT FOUND\n", name)
			continue
		}
		fmt.Printf("detail %s type=%s typeInfo=%d template=%d udt=%v\n", actual, tag.Info.Type, tag.Info.TypeInfo, tag.Info.Template_ID(), tag.UDT != nil)
		if id := tag.Info.Template_ID(); id != 0 {
			desc, err := client.ListMembers(uint32(id))
			if err != nil {
				fmt.Println("members error", err)
				continue
			}
			fmt.Printf("udt %s members %d\n", desc.Name, len(desc.Members))
			for _, m := range desc.Members {
				fmt.Printf("  %s offset=%d type=%d\n", m.Name, m.Info.Offset, m.Info.Type)
			}
		}
	}
}

func readNamed(ip string, names []string) {
	client := gologix.NewClient(ip)
	client.SocketTimeout = 8 * time.Second
	if err := client.Connect(); err != nil {
		fmt.Println("connect failed:", err)
		return
	}
	defer client.Disconnect()
	for pass := 1; pass <= 2; pass++ {
		fmt.Printf("pass %d\n", pass)
		for _, name := range names {
			var v float32
			if strings.HasPrefix(name, "ks_water") {
				var n int32
				if err := client.Read(name, &n); err != nil {
					fmt.Printf("%s\t%s\n", name, err)
					continue
				}
				fmt.Printf("%s\t%d\n", name, n)
				continue
			}
			if err := client.Read(name, &v); err != nil {
				fmt.Printf("%s\t%s\n", name, err)
				continue
			}
			fmt.Printf("%s\t%g\n", name, v)
		}
		if pass == 1 {
			time.Sleep(5 * time.Second)
		}
	}
}

func findTag(client *gologix.Client, name string) (gologix.KnownTag, string, bool) {
	if tag, ok := client.KnownTags[name]; ok {
		return tag, name, true
	}
	want := strings.ToLower(name)
	for key, tag := range client.KnownTags {
		if strings.ToLower(key) == want {
			return tag, key, true
		}
	}
	return gologix.KnownTag{}, "", false
}

func readValue(client *gologix.Client, name string, typ gologix.CIPType) string {
	switch typ {
	case gologix.CIPTypeBOOL:
		var v bool
		if err := client.Read(name, &v); err != nil {
			return err.Error()
		}
		return fmt.Sprint(v)
	case gologix.CIPTypeREAL:
		var v float32
		if err := client.Read(name, &v); err != nil {
			return err.Error()
		}
		return fmt.Sprint(v)
	case gologix.CIPTypeDINT:
		var v int32
		if err := client.Read(name, &v); err != nil {
			return err.Error()
		}
		return fmt.Sprint(v)
	case gologix.CIPTypeINT:
		var v int16
		if err := client.Read(name, &v); err != nil {
			return err.Error()
		}
		return fmt.Sprint(v)
	default:
		var acc int32
		if err := client.Read(name+".ACC", &acc); err == nil {
			var pre int32
			_ = client.Read(name+".PRE", &pre)
			return fmt.Sprintf("ACC=%d PRE=%d", acc, pre)
		}
		var real float32
		if err := client.Read(name, &real); err == nil {
			return fmt.Sprint(real)
		}
		return fmt.Sprintf("unread type %s", typ)
	}
}
