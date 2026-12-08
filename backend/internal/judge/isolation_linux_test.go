package judge

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/sandbox"
)

func TestRealNsJailHostBoundaries(t *testing.T) {
	root, nsjail := os.Getenv("JUDGE_TEST_CGROUP_ROOT"), os.Getenv("JUDGE_TEST_NSJAIL")
	if root == "" || nsjail == "" {
		t.Skip("requires a dedicated Linux cgroup and NsJail")
	}
	executor, err := sandbox.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := filepath.Abs("../sandbox/profiles/cpp_compile.cfg")
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "host-owned-probe.txt")
	if err := os.WriteFile(marker, []byte("disposable isolation marker"), 0o644); err != nil {
		t.Fatal(err)
	}
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	source := fmt.Sprintf(`
#include <arpa/inet.h>
#include <cstdio>
#include <fcntl.h>
#include <netinet/in.h>
#include <sys/socket.h>
#include <unistd.h>
#if __has_include(%q)
#error Compiler can access a host file
#endif
int main() {
    const bool file_hidden = access(%q, R_OK) != 0;
    const bool proc_hidden = access("/proc/self/status", R_OK) != 0;
    const bool own_pid_namespace = getpid() == 1;
    const int file = open("/boundary-probe", O_CREAT | O_EXCL | O_WRONLY, 0600);
    const bool root_readonly = file < 0;
    if (file >= 0) close(file);
    const int fd = socket(AF_INET, SOCK_STREAM, 0);
    sockaddr_in address{};
    address.sin_family = AF_INET;
    address.sin_port = htons(%d);
    address.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    const bool host_listener_unreachable =
        fd < 0 || connect(fd, reinterpret_cast<const sockaddr*>(&address), sizeof(address)) != 0;
    if (fd >= 0) close(fd);
    std::printf("%%d %%d %%d %%d %%d", file_hidden, proc_hidden, own_pid_namespace, root_readonly, host_listener_unreachable);
}
`, marker, marker, listener.Addr().(*net.TCPAddr).Port)

	task := testTask()
	task.TimeLimitMS = 2000
	task.TestCases = task.TestCases[:1]
	task.TestCases[0].ExpectedOutputs = [][]byte{[]byte("1 1 1 1 1")}
	runner := Runner{Executor: executor, NsJailPath: nsjail, ProfilePath: profile,
		CheckerPath: buildTestChecker(t), Workspace: t.TempDir()}
	result, err := runner.Judge(t.Context(), task, []byte(source))
	if err != nil || result.Verdict != "accepted" {
		t.Fatalf("host boundary probe: %+v, %v", result, err)
	}
}
