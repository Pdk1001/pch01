@echo off
echo Building PLC NATS Service...

:: Set paths
set "SRC_DIR=%~dp0"
set "DIST_DIR=%~dp0..\bin"
set "CONFIG_DIR=%~dp0..\config"
set "INSTALL_DIR=%~dp0..\install"

:: Clean previous build
if exist "%DIST_DIR%" rmdir /s /q "%DIST_DIR%"
if exist "%SRC_DIR%\build" rmdir /s /q "%SRC_DIR%\build"
if exist "%SRC_DIR%\__pycache__" rmdir /s /q "%SRC_DIR%\__pycache__"

:: Build executable
pyinstaller --clean ^
    --distpath "%DIST_DIR%" ^
    --workpath "%SRC_DIR%\build" ^
    --specpath "%SRC_DIR%" ^
    "%SRC_DIR%\plc_nats_service.spec"

:: Create required directories
mkdir "%DIST_DIR%\config" 2>nul
mkdir "%DIST_DIR%\logs" 2>nul

:: Copy configuration files
xcopy /y /s "%CONFIG_DIR%\*" "%DIST_DIR%\config\"

echo Build complete.
pause 