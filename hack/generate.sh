#!/bin/sh

cd `dirname $0`

php generator/main.php > ../pkg/constraint_testcase.go
