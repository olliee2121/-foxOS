.PHONY: help test race vet native py-tests check package kernel-report clean

help:
	@printf '%s\n' \
	  'make test     Run Go unit tests' \
	  'make race     Run Go race tests' \
	  'make vet      Run go vet' \
	  'make py-tests Run metadata script unit tests' \
	  'make native   Build and test the headless ofox-win SDK' \
	  'make check    Run Go, native and shell checks' \
	  'make package  Build the downloadable development kit' \
	  'make kernel-report Refresh upstream kernel release metadata' \
	  'make clean    Remove generated build and dist outputs'

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

native:
	cmake -S sdk -B build/ofox-win -G Ninja -DCMAKE_BUILD_TYPE=Debug -DOFOX_WITH_LIBDRM=OFF
	cmake --build build/ofox-win --parallel
	ctest --test-dir build/ofox-win --output-on-failure --no-tests=error

py-tests:
	python3 -m unittest discover -s scripts/tests -v

check: test race vet py-tests native
	@find scripts -type f -name '*.sh' -print0 | xargs -0 -r -n1 bash -n

package:
	./scripts/package-devkit.sh

kernel-report:
	python3 scripts/query-kernel-tracks.py --output dist/kernel-tracks.json

clean:
	rm -rf build/ofox-win build/package-devkit dist
