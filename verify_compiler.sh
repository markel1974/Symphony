#!/bin/bash
set -e

cd /Users/tinmr305/Development/go/src/github.com/markel1974/symphony

echo "=== Step 1: Compile test_16_channels.go with debug output ==="
echo "Building test binary..."
GOROOT=/Users/tinmr305/Development/go/1.24.4/go1.24.4 GOTOOLCHAIN=local /Users/tinmr305/Development/go/1.24.4/go1.24.4/bin/go build -o /tmp/symphony-verify .

echo ""
echo "=== Step 2: Run with debug to see bytecode ==="
echo "Running test_16_channels with -z flag..."
/tmp/symphony-verify -z src/compilers/native/stub/tests/test_16_channels.go > /tmp/verify_bytecode.log 2>&1 || true

echo ""
echo "=== Step 3: Extract constants and bytecode ==="
echo "Showing constant table:"
grep -A 100 "^---- Constants ----" /tmp/verify_bytecode.log | head -80

echo ""
echo "=== Step 4: Check if bytecode compiled successfully ==="
if grep -q "invalid constant index" /tmp/verify_bytecode.log; then
    echo "❌ VM execution failed (expected - this is the bug we're investigating)"
    grep "invalid constant index" /tmp/verify_bytecode.log
else
    echo "✓ No VM errors in output"
fi

echo ""
echo "=== Step 5: Check if compiler produced valid bytecode ==="
# Look for the disassembled bytecode
if grep -q "^0006 => func.*'main'" /tmp/verify_bytecode.log; then
    echo "✓ Compiler successfully produced bytecode for 'main' function"
    echo ""
    echo "Main function bytecode:"
    awk '/^0006 => func.*main/,/^total objects/' /tmp/verify_bytecode.log | head -60
else
    echo "❌ Compiler failed to produce bytecode"
fi

echo ""
echo "=== Step 6: Check worker function ==="
if grep -q "^0005 => func.*'worker'" /tmp/verify_bytecode.log; then
    echo "✓ Compiler successfully produced bytecode for 'worker' function"
    echo ""
    echo "Worker function bytecode:"
    awk '/^0005 => func.*worker/,/^0006/' /tmp/verify_bytecode.log
else
    echo "❌ Worker function not found in bytecode"
fi

echo ""
echo "=== Verification complete! ==="
echo "Full output saved to: /tmp/verify_bytecode.log"