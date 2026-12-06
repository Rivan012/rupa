@echo off
setlocal
where go >nul 2>&1
if errorlevel 1 (
    echo Go belum terpasang atau tidak ada di PATH. Pasang Go 1.22+ terlebih dahulu. 1>&2
    exit /b 1
)
pushd "%~dp0"
go run ./cmd/rupa %*
set "EXIT_CODE=%ERRORLEVEL%"
popd
exit /b %EXIT_CODE%
