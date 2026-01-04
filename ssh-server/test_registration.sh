#!/bin/bash

# Test script for team registration and authentication
# This tests the registration flow without starting the SSH server

echo "╔═══════════════════════════════════════════════════════════╗"
echo "║        LuckHack Team Registration Test                   ║"
echo "╚═══════════════════════════════════════════════════════════╝"
echo ""

# Clean up any existing test data
if [ -f "teams.json" ]; then
    echo "Backing up existing teams.json to teams.json.backup"
    cp teams.json teams.json.backup
fi

# Test 1: Register a team
echo "Test 1: Registering a test team..."
echo "TestTeam1" > /tmp/test_input.txt
echo "test1@example.com" >> /tmp/test_input.txt
echo "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIK8test1key test1@localhost" >> /tmp/test_input.txt

go run cmd/register/main.go < /tmp/test_input.txt

if [ $? -eq 0 ]; then
    echo "✓ Test 1 passed: Team registered successfully"
else
    echo "✗ Test 1 failed: Registration failed"
    exit 1
fi

echo ""
echo "Test 2: Verify teams.json was created..."
if [ -f "teams.json" ]; then
    echo "✓ Test 2 passed: teams.json exists"
    echo "Content:"
    cat teams.json
else
    echo "✗ Test 2 failed: teams.json not found"
    exit 1
fi

echo ""
echo "Test 3: Try to register with same key (should fail)..."
go run cmd/register/main.go < /tmp/test_input.txt 2>&1 | grep -q "already registered"

if [ $? -eq 0 ]; then
    echo "✓ Test 3 passed: Duplicate key rejected"
else
    echo "✗ Test 3 failed: Should reject duplicate key"
    exit 1
fi

echo ""
echo "Test 4: Register second team with different key..."
echo "TestTeam2" > /tmp/test_input2.txt
echo "test2@example.com" >> /tmp/test_input2.txt
echo "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIK8test2key test2@localhost" >> /tmp/test_input2.txt

go run cmd/register/main.go < /tmp/test_input2.txt > /dev/null 2>&1

if [ $? -eq 0 ]; then
    echo "✓ Test 4 passed: Second team registered"
    echo "Total teams registered:"
    grep -c '"id"' teams.json
else
    echo "✗ Test 4 failed: Second registration failed"
    exit 1
fi

echo ""
echo "╔═══════════════════════════════════════════════════════════╗"
echo "║              All Tests Passed!                            ║"
echo "╚═══════════════════════════════════════════════════════════╝"
echo ""
echo "teams.json contents:"
cat teams.json

# Cleanup
rm -f /tmp/test_input.txt /tmp/test_input2.txt

echo ""
echo "To restore original teams.json (if it existed):"
echo "  mv teams.json.backup teams.json"
