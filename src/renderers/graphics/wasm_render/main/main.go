//go:build js && wasm

package main

import (
	"log"
	"syscall/js"

	symphony "github.com/markel1974/symphony/src"
	"github.com/markel1974/symphony/src/config"
	"github.com/markel1974/symphony/src/kernel/apps/viewer"
	"github.com/markel1974/symphony/src/kernel/frontend/authenticator"
	wasmfrontend "github.com/markel1974/symphony/src/kernel/frontend/wasm"
	"github.com/markel1974/symphony/src/kernel/interfaces"
	"github.com/markel1974/symphony/src/kernel/process"
	"github.com/markel1974/symphony/src/references"
)

//GO <= 1.20 cp $GOROOT/misc/wasm/wasm_exec.js src/renderers/graphics/wasm_render/server/static_content/
//GO  > 1.20 cp $GOROOT/lib/wasm/wasm_exec.js src/renderers/graphics/wasm_render/server/static_content/
//cp index.html in static_content
//GOOS=js GOARCH=wasm go build -o ./src/renderers/graphics/wasm_render/server/static_content/symphony.wasm ./src/renderers/graphics/wasm_render/main

func createWasmShell(target references.IComponent, requireAuth bool, user string, pass string) error {
	run := func(proc interfaces.IUserProcess, args []string) error {
		return nil
	}
	t := process.NewCommand("bin", interfaces.CommandTypeDirectory, nil, false, run)
	t.SetHelp("Bin", "Bin")
	cmd := target.GetCommand()
	_ = t.AddCommand(cmd)
	_ = t.AddCommand(viewer.CreateViewer(target))
	_ = t.AddCommand(viewer.CreatePrint(target))
	_ = t.AddCommand(viewer.CreateCommand(target))

	var auth interfaces.IAuthenticator
	if requireAuth {
		if user == "" {
			user = "u"
		}
		if pass == "" {
			pass = "p"
		}
		simpleAuth := authenticator.NewSimpleAuthenticator()
		if err := simpleAuth.Setup(user, pass); err != nil {
			return err
		}
		auth = simpleAuth
	}

	k := wasmfrontend.NewServer(nil, auth, false)
	k.SetPrompt(" % ")
	k.SetTemplate(t)
	k.Start()
	return nil
}

func main() {
	var cCarts []*config.Cartridge = nil

	symphonyConfig := js.Global().Get("symphonyConfig")
	if symphonyConfig.IsUndefined() {
		log.Println("undefined symphonyConfig")
		return
	}
	if symphonyConfig.Type() != js.TypeObject {
		log.Println("invalid symphonyConfig type")
		return
	}

	useStub, _ := JsBooleanToGoBool(symphonyConfig.Get("useStub"))
	if useStub {
		var err error
		cart, err := config.NewCartridge("", "mayhem.crt", "mayhem.crt", _stub)
		if err != nil {
			log.Println(err)
			return
		}
		cCarts = []*config.Cartridge{cart}
	} else {
		cartName, _ := JsStringToGoString(symphonyConfig.Get("cartridgeName"))
		if len(cartName) > 0 {
			cartBuffer, err := JsBufferToGoBytes(symphonyConfig.Get("cartridgeBuffer"))
			if err != nil {
				log.Println(err)
				return
			}
			var cart *config.Cartridge
			cart, err = config.NewCartridge("", cartName, cartName, cartBuffer)
			if err != nil {
				log.Println(err)
				return
			}
			cCarts = []*config.Cartridge{cart}
		}
	}

	noShell, _ := JsBooleanToGoBool(symphonyConfig.Get("noShell"))
	consoleAuth, _ := JsBooleanToGoBool(symphonyConfig.Get("consoleAuth"))
	consoleUser, _ := JsStringToGoString(symphonyConfig.Get("consoleUser"))
	consolePass, _ := JsStringToGoString(symphonyConfig.Get("consolePass"))

	gFactory := NewGraphicsFactory()
	aFactory := NewAudioFactory()

	opt := symphony.NewOptions(gFactory, aFactory)
	opt.Cartridges = cCarts

	emulator := symphony.New()
	if err := emulator.Setup(opt); err != nil {
		log.Println(err)
		return
	}
	if !noShell {
		if board := emulator.GetBoard(); board != nil {
			if err := createWasmShell(board, consoleAuth, consoleUser, consolePass); err != nil {
				log.Println("failed to initialize WASM VT100 shell:", err)
			}
		}
	}
	if err := emulator.Start(); err != nil {
		log.Println(err)
		return
	}
}
