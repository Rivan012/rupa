include .env
export

.PHONY: doctor desktop android install logs clean test

doctor:
	@go version
	@test -d "$(ANDROID_HOME)" && echo "SDK ok" || echo "ANDROID_HOME tidak valid"
	@test -d "$(ANDROID_NDK_HOME)" && echo "NDK ok" || echo "ANDROID_NDK_HOME tidak valid"
	@adb devices

desktop:
	go run ./examples/todo

android:
	go run ./cmd/rupa build android --abis=$(ANDROID_ABIS)

install: android
	adb $(if $(ADB_DEVICE),-s $(ADB_DEVICE),) install -r build/app-debug.apk
	adb shell monkey -p $(APP_ID) 1

logs:
	adb logcat -s gofw:V GoLog:V

test:
	go test ./core/... ./widget/...

clean:
	rm -rf build dist
