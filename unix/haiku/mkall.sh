#!/usr/bin/env bash
# Copyright 2009 The Go Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# This script runs or (given -n) prints suggested commands to generate files for
# the Architecture/OS specified by the GOARCH and GOOS environment variables.
# See README.md for more information about how the build system works.

GOOSARCH="${GOOS}_${GOARCH}"

# defaults

syscall_file="../syscall_$GOOSARCH.go"
mksyscall="go run mksyscall.go -openbsd -tags $GOOS,$GOARCH $syscall_file"

mkerrors="./mkerrors.sh"

syscalls_header="syscalls.h"
mksysnum="go run mksysnum.go $syscalls_header"

types_file="types.go"
mktypes="go tool cgo -godefs $types_file | go run mkpost.go"

# mkasm=
# mksysctl=""
# zsysctl="zsysctl_$GOOSARCH.go"

run="sh"
cmd=""

case "$1" in
-syscalls)
	for i in zsyscall*go
	do
		# Run the command line that appears in the first line
		# of the generated file to regenerate it.
		sed 1q $i | sed 's;^// ;;' | sh > _$i && gofmt < _$i > $i
		rm _$i
	done
	exit 0
	;;
-n)
	run="cat"
	cmd="echo"
	shift
esac

case "$#" in
0)
	;;
*)
	echo 'usage: mkall.sh [-n]' 1>&2
	exit 2
esac

if [[ "$GOOS" = "linux" ]]; then
	# Use the Docker-based build system
	# Files generated through docker (use $cmd so you can Ctl-C the build or run)
	set -e
	$cmd docker build --tag generate:$GOOS $GOOS
	$cmd docker run --rm --interactive --tty --volume $(cd -- "$(dirname -- "$0")/.." && pwd):/build generate:$GOOS
	exit
fi

case "$GOOSARCH" in
_* | *_ | _)
	echo 'undefined $GOOS_$GOARCH:' "$GOOSARCH" 1>&2
	exit 1
	;;
esac

out_syscall_file="zsyscall_$GOOSARCH.go"
out_sysnum_file="zsysnum_$GOOSARCH.go"
out_types_file="ztypes_$GOOSARCH.go"
out_errors_file="zerrors_$GOOSARCH.go"

(


	if [ -n "$mkerrors" ]; then echo "$mkerrors | gofmt > $out_errors_file"; fi
	if [ -n "$mksyscall" ]; then echo "$mksyscall > $out_syscall_file"; fi
	if [ -n "$mksysctl" ]; then echo "$mksysctl | gofmt > $zsysctl"; fi
	if [ -n "$mksysnum" ]; then echo "$mksysnum | gofmt > $out_sysnum_file"; fi
	if [ -n "$mktypes" ]; then echo "$mktypes > $out_types_file"; fi
	if [ -n "$mkasm" ]; then echo "$mkasm $GOOS $GOARCH"; fi

	echo "mv $out_syscall_file $out_sysnum_file $out_types_file $out_errors_file .."
	echo "rm -rf _obj"

) | $run
