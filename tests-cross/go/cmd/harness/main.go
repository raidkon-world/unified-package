package main

import (
	"fmt"
	"os"
	"time"

	"zetep/module-data-bridge/ext/raidkon-unified/sdk/go/src/async"
	"zetep/module-data-bridge/ext/raidkon-unified/sdk/go/src/servicebridge/protocol"
	"zetep/module-data-bridge/ext/raidkon-unified/sdk/go/src/servicebridge"
)

func main() {
	sock := os.Args[1]
	lang := "ts"
	if len(os.Args) > 2 {
		lang = os.Args[2]
	}
	server, err := servicebridge.NewServer(servicebridge.ServerOption{Socket: sock})
	if err != nil {
		panic(err)
	}
	defer server.Close()

	server.OnEvent(func(ev servicebridge.Event) {
		if c, ok := ev.(*servicebridge.EventNewCall); ok {
			_ = c.Resolve(protocol.MetaOnly(map[string]any{"lang": lang}))
		}
	})
	go func() { _, _ = async.Await(server.Loop(0)) }()

	time.Sleep(50 * time.Millisecond)
	fmt.Println("ready")
	select {}
}
