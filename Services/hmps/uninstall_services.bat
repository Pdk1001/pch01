@echo off
:: Uninstalls HMPS NSSM services (run as Administrator)
echo Stopping and removing HMPS services...

nssm stop HMPS_Publisher
nssm remove HMPS_Publisher confirm

nssm stop HMPS_DowntimeTracker
nssm remove HMPS_DowntimeTracker confirm

echo Done.
