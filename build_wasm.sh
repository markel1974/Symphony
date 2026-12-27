TARGET="./src/renderers/graphics/wasm_render/server/static_content/symphony.wasm"

rm ${TARGET}
GOOS=js GOARCH=wasm go build -o ${TARGET} ./src/renderers/graphics/wasm_render/main