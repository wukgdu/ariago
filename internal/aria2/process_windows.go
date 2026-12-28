//go:build windows

package aria2

import (
	"log"
	"os/exec"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

func configureProcess(cmd *exec.Cmd) {}

// containProcess puts the started process in a Job Object with
// kill-on-close, so terminating the job stops aria2 and any children it
// spawned without shelling out to taskkill.
func containProcess(cmd *exec.Cmd) (kill func(), cleanup func()) {
	if cmd.Process == nil {
		return func() {}, func() {}
	}
	directKill := func() { _ = cmd.Process.Kill() }
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		log.Printf("aria2: create job object: %v", err)
		return directKill, func() {}
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}
	_, err = windows.SetInformationJobObject(
		job,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	)
	if err != nil {
		_ = windows.CloseHandle(job)
		log.Printf("aria2: configure job object: %v", err)
		return directKill, func() {}
	}
	proc, err := windows.OpenProcess(
		windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE,
		false,
		uint32(cmd.Process.Pid),
	)
	if err != nil {
		_ = windows.CloseHandle(job)
		log.Printf("aria2: open process for job: %v", err)
		return directKill, func() {}
	}
	err = windows.AssignProcessToJobObject(job, proc)
	_ = windows.CloseHandle(proc)
	if err != nil {
		_ = windows.CloseHandle(job)
		log.Printf("aria2: assign process to job: %v", err)
		return directKill, func() {}
	}
	var once sync.Once
	closeJob := func() {
		once.Do(func() { _ = windows.CloseHandle(job) })
	}
	return closeJob, closeJob
}
