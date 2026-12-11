package env

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// Ported from upstream's packages/env/test/ssh.test.ts (d2e7d8b7c): a
// disposable sshd on localhost with its own host key, client key and home
// directory, reached through the system ssh.

type sshFixture struct {
	root, home string
	target     SSHTarget
	// daemon is the binary the cases deploy, and deployedName its remote name.
	daemon       string
	deployedName string
}

func findSSHD() string {
	if path, err := exec.LookPath("sshd"); err == nil {
		return path
	}
	if _, err := os.Stat("/usr/sbin/sshd"); err == nil {
		return "/usr/sbin/sshd"
	}
	return ""
}

func freePort(t *testing.T) int {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	mustDo(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	return port
}

func startSSHD(t *testing.T) *sshFixture {
	t.Helper()
	sshd := findSSHD()
	if runtime.GOOS == "windows" || sshd == "" {
		t.Skip("no sshd to test against")
	}
	for _, program := range []string{"ssh", "ssh-keygen"} {
		if _, err := exec.LookPath(program); err != nil {
			t.Skipf("no %s", program)
		}
	}
	root := tempDir(t, "pi-env-ssh-")
	home := filepath.Join(root, "home")
	// An XDG_DATA_HOME the remote sets, which pi-env follows nowhere.
	dataHome := filepath.Join(root, "share")
	mustDo(t, os.MkdirAll(home, 0o755))
	keygen := func(name string) {
		out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", filepath.Join(root, name)).CombinedOutput()
		if err != nil {
			t.Fatalf("ssh-keygen: %v %s", err, out)
		}
	}
	keygen("host_key")
	keygen("client_key")
	clientKey, err := os.ReadFile(filepath.Join(root, "client_key.pub"))
	mustDo(t, err)
	mustDo(t, os.WriteFile(filepath.Join(root, "authorized_keys"), clientKey, 0o600))
	port := freePort(t)
	config := strings.Join([]string{
		"Port " + itoa(port),
		"ListenAddress 127.0.0.1",
		"HostKey " + filepath.Join(root, "host_key"),
		"AuthorizedKeysFile " + filepath.Join(root, "authorized_keys"),
		"PidFile " + filepath.Join(root, "sshd.pid"),
		"PasswordAuthentication no",
		"KbdInteractiveAuthentication no",
		"StrictModes no",
		"SetEnv HOME=" + home + " XDG_DATA_HOME=" + dataHome,
		"",
	}, "\n")
	mustDo(t, os.WriteFile(filepath.Join(root, "sshd_config"), []byte(config), 0o644))
	mustDo(t, os.WriteFile(filepath.Join(root, "ssh_config"), nil, 0o644))
	server := exec.Command(sshd, "-D", "-e", "-f", filepath.Join(root, "sshd_config"))
	mustDo(t, server.Start())
	t.Cleanup(func() {
		_ = server.Process.Kill()
		_ = server.Wait()
	})
	waitFor(t, 5*time.Second, "sshd to listen", func() bool {
		conn, err := net.Dial("tcp", "127.0.0.1:"+itoa(port))
		if err == nil {
			conn.Close()
		}
		return err == nil
	})
	me, err := user.Current()
	mustDo(t, err)
	binary, err := os.ReadFile(testDaemon)
	mustDo(t, err)
	sum := sha256.Sum256(binary)
	return &sshFixture{
		root: root, home: home,
		target: SSHTarget{
			Host: "127.0.0.1", Port: port, User: me.Username,
			IdentityFile:   filepath.Join(root, "client_key"),
			KnownHostsFile: filepath.Join(root, "known_hosts"),
			HostKeyAlias:   "pi-env-test",
			ConfigFile:     filepath.Join(root, "ssh_config"),
		},
		daemon:       testDaemon,
		deployedName: "pi-env-" + hex.EncodeToString(sum[:])[:32],
	}
}

func (f *sshFixture) options() SSHConnectOptions {
	return SSHConnectOptions{SSHTarget: f.target, Binary: f.daemon}
}

// tools is the Tools folder the daemon is deployed to (docs/paths.md);
// macOS's has a space (Application Support), which every remote command must
// quote.
func (f *sshFixture) tools() string {
	if runtime.GOOS == "darwin" {
		return filepath.Join(f.home, "Library", "Application Support", "Pi", "Tools")
	}
	return filepath.Join(f.home, ".local", "share", "pi", "tools")
}

func sameFile(t *testing.T, a, b string) bool {
	t.Helper()
	x, err := os.ReadFile(a)
	mustDo(t, err)
	y, err := os.ReadFile(b)
	mustDo(t, err)
	return bytes.Equal(x, y)
}

func TestSSHBootstrap(t *testing.T) {
	f := startSSHD(t)
	ctx := background()

	t.Run("refuses an untrusted host, then deploys and runs the daemon once its key is accepted", func(t *testing.T) {
		var unknown *HostKeyUnknownError
		if _, _, err := ConnectSSH(ctx, f.options()); !errors.As(err, &unknown) {
			t.Fatalf("untrusted host: %#v", err)
		}
		scanned, err := ScanHostKey(ctx, f.target)
		mustDo(t, err)
		fingerprint, err := exec.Command("ssh-keygen", "-lf", filepath.Join(f.root, "host_key.pub")).Output()
		mustDo(t, err)
		if expected := strings.Split(string(fingerprint), " ")[1]; !strings.Contains(strings.Join(scanned.Fingerprints, "\n"), expected) {
			t.Fatalf("fingerprints %q lack %s", scanned.Fingerprints, expected)
		}
		mustDo(t, AcceptHostKey(f.target, scanned.Lines))

		mustDo(t, os.MkdirAll(f.tools(), 0o755))
		mustDo(t, os.WriteFile(filepath.Join(f.tools(), "pi-env-0123456789abcdef0123456789abcdef"), []byte("old"), 0o644))
		// The old layout's Tools folder is left as it is.
		oldTools := filepath.Join(f.home, ".pi/mobile/tools")
		mustDo(t, os.MkdirAll(oldTools, 0o755))
		mustDo(t, os.WriteFile(filepath.Join(oldTools, "pi-env-0123456789abcdef0123456789abcdef"), []byte("old"), 0o644))
		connection, remote, err := ConnectSSH(ctx, f.options())
		mustDo(t, err)
		defer connection.Close()
		if remote.Home != f.home {
			t.Fatalf("home %q, want %q", remote.Home, f.home)
		}
		if remote.DataHome != "" {
			t.Fatalf("XDG_DATA_HOME is not followed: DataHome %q", remote.DataHome)
		}
		if !sameFile(t, filepath.Join(f.tools(), f.deployedName), f.daemon) {
			t.Fatal("the deployed daemon differs")
		}
		// Daemons of other contents are removed.
		entries, err := os.ReadDir(f.tools())
		mustDo(t, err)
		var names []string
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), "pi-env-") {
				names = append(names, entry.Name())
			}
		}
		if !reflect.DeepEqual(names, []string{f.deployedName}) {
			t.Fatalf("tools %v", names)
		}
		if old, err := os.ReadDir(oldTools); err != nil || len(old) != 1 || old[0].Name() != "pi-env-0123456789abcdef0123456789abcdef" {
			t.Fatalf("the old Tools folder changed: %v %v", old, err)
		}
		env := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: connection, ID: "pi-env:test", Cwd: f.home})
		mustDo(t, env.WriteFile(ctx, "over-ssh.txt", []byte("hello")))
		if text, err := env.ReadTextFile(ctx, "over-ssh.txt"); err != nil || text != "hello" {
			t.Fatalf("read %q %v", text, err)
		}
		var out, errOut strings.Builder
		result, err := env.RunProgram(ctx, []string{"sh", "-c", `printf "%s" "$HOME"`}, &RunOptions{OnOutput: collectInto(&out, &errOut)})
		if err != nil || result.ExitCode != 0 || out.String() != f.home {
			t.Fatalf("exec: %+v %v %q", result, err, out.String())
		}
	})

	t.Run("reuses a verified daemon and replaces a tampered one", func(t *testing.T) {
		file := filepath.Join(f.tools(), f.deployedName)
		before, err := os.Stat(file)
		mustDo(t, err)
		connection, _, err := ConnectSSH(ctx, f.options())
		mustDo(t, err)
		connection.Close()
		if after, err := os.Stat(file); err != nil || !after.ModTime().Equal(before.ModTime()) {
			t.Fatal("a verified daemon was deployed again")
		}
		mustDo(t, os.WriteFile(file, []byte("tampered"), 0o700))
		connection, _, err = ConnectSSH(ctx, f.options())
		mustDo(t, err)
		defer connection.Close()
		if !sameFile(t, file, f.daemon) {
			t.Fatal("the tampered daemon was kept")
		}
		if info, err := connection.Info(ctx); err != nil || info.Home != f.home {
			t.Fatalf("info %+v %v", info, err)
		}
	})

	t.Run("verifies the daemon again before starting it after a lost connection", func(t *testing.T) {
		connection, _, err := ConnectSSH(ctx, f.options())
		mustDo(t, err)
		defer connection.Close()
		file := filepath.Join(f.tools(), f.deployedName)
		info, err := connection.Info(ctx)
		mustDo(t, err)
		killPID(t, info.PID)
		time.Sleep(300 * time.Millisecond)
		// Linux refuses to write a running program's file.
		mustDo(t, os.WriteFile(file, []byte("tampered"), 0o700))
		// The next start redeploys the verified binary instead of running
		// whatever is there.
		again, err := connection.Info(ctx)
		if err != nil || again.PID == info.PID {
			t.Fatalf("restart: %+v %v", again, err)
		}
		if !sameFile(t, file, f.daemon) {
			t.Fatal("the tampered daemon was run")
		}
	})

	t.Run("lists files over SSH as the local environment lists them", func(t *testing.T) {
		tree := filepath.Join(f.home, "tree")
		for _, file := range []string{"a/b.txt", "a/c/d.txt", ".hidden", "out/x.js", "skip/y.txt", ".git/HEAD"} {
			mustDo(t, os.MkdirAll(filepath.Dir(filepath.Join(tree, file)), 0o755))
			mustDo(t, os.WriteFile(filepath.Join(tree, file), nil, 0o644))
		}
		mustDo(t, os.Mkdir(filepath.Join(tree, "empty"), 0o755))
		mustDo(t, os.WriteFile(filepath.Join(tree, ".gitignore"), []byte("out/\n"), 0o644))
		connection, _, err := ConnectSSH(ctx, f.options())
		mustDo(t, err)
		defer connection.Close()
		local := newConnection(t)
		remote := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: connection, ID: "pi-env:test", Cwd: f.home})
		listing, err := remote.ListFiles(ctx, "tree", &ListFilesOptions{Exclude: []string{"skip"}})
		mustDo(t, err)
		want := FileListing{Entries: []FileListEntry{
			{".gitignore", "file"}, {".hidden", "file"}, {"a", "directory"}, {"a/b.txt", "file"},
			{"a/c", "directory"}, {"a/c/d.txt", "file"}, {"empty", "directory"},
		}}
		if !reflect.DeepEqual(listing, want) {
			t.Fatalf("remote listing %+v", listing)
		}
		env := NewLocalExecutionEnv(LocalExecutionEnvOptions{Connection: local, Cwd: f.home})
		if got, err := env.ListFiles(ctx, "tree", &ListFilesOptions{Exclude: []string{"skip"}}); err != nil || !reflect.DeepEqual(got, listing) {
			t.Fatalf("local listing %+v %v", got, err)
		}
	})

	t.Run("starts the daemon through the login shell only when asked", func(t *testing.T) {
		// The login shell is the account's shell: sh and bash read .profile,
		// zsh (the macOS default) reads .zprofile.
		mustDo(t, os.WriteFile(filepath.Join(f.home, ".profile"), []byte("export PI_ENV_LOGIN=yes\n"), 0o644))
		mustDo(t, os.WriteFile(filepath.Join(f.home, ".zprofile"), []byte("export PI_ENV_LOGIN=yes\n"), 0o644))
		login := func(loginShell bool) string {
			options := f.options()
			options.LoginShell = loginShell
			connection, _, err := ConnectSSH(ctx, options)
			mustDo(t, err)
			defer connection.Close()
			env := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: connection, ID: "pi-env:test", Cwd: f.home})
			var out, errOut strings.Builder
			_, err = env.RunProgram(ctx, []string{"sh", "-c", `printf "%s" "$PI_ENV_LOGIN"`}, &RunOptions{OnOutput: collectInto(&out, &errOut)})
			mustDo(t, err)
			return out.String()
		}
		if got := login(false); got != "" {
			t.Fatalf("without a login shell: %q", got)
		}
		if got := login(true); got != "yes" {
			t.Fatalf("with a login shell: %q", got)
		}
	})

	t.Run("connects lazily and reports a failed start as the error of the operation", func(t *testing.T) {
		lazyTarget := f.target
		lazyTarget.KnownHostsFile = filepath.Join(f.root, "lazy_known_hosts")
		connection, remote := SSHConnection(SSHConnectOptions{SSHTarget: lazyTarget, Binary: f.daemon})
		defer connection.Close()
		if remote() != nil {
			t.Fatal("remote known before the first start")
		}
		env := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: connection, ID: "pi-env:test", Cwd: f.home})
		// Nothing is trusted yet: each operation fails with the reason and
		// tries again.
		if _, err := env.ReadTextFile(ctx, "missing.txt"); err == nil || !strings.Contains(err.Error(), "not trusted") {
			t.Fatalf("untrusted read: %v", err)
		}
		if _, err := env.RunProgram(ctx, []string{"sh", "-c", "exit 0"}, nil); errorCode(err) != "spawn_error" {
			t.Fatalf("untrusted exec: %v", err)
		}
		scanned, err := ScanHostKey(ctx, lazyTarget)
		mustDo(t, err)
		mustDo(t, AcceptHostKey(lazyTarget, scanned.Lines))
		if result, err := env.RunProgram(ctx, []string{"sh", "-c", "exit 0"}, nil); err != nil || result.ExitCode != 0 {
			t.Fatalf("trusted exec: %+v %v", result, err)
		}
		if detected := remote(); detected == nil || detected.Home != f.home {
			t.Fatalf("remote %+v", detected)
		}
	})

	t.Run("accepts only host keys for the alias and never replaces a trusted key silently", func(t *testing.T) {
		knownHosts := filepath.Join(f.root, "accept_known_hosts")
		scoped := f.target
		scoped.KnownHostsFile = knownHosts
		key := func(name string) string {
			file := filepath.Join(f.root, name)
			out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", file).CombinedOutput()
			if err != nil {
				t.Fatalf("ssh-keygen: %v %s", err, out)
			}
			public, err := os.ReadFile(file + ".pub")
			mustDo(t, err)
			return strings.Join(strings.Split(string(public), " ")[:2], " ")
		}
		first, second := key("accept_first"), key("accept_second")
		if err := AcceptHostKey(scoped, []string{"other-alias " + first}); err == nil {
			t.Fatal("accepted a line for another alias")
		}
		if err := AcceptHostKey(scoped, []string{"@cert-authority pi-env-test " + first}); err == nil {
			t.Fatal("accepted a marker line")
		}
		done := make(chan error, 2)
		for i := 0; i < 2; i++ {
			go func() { done <- AcceptHostKey(scoped, []string{"pi-env-test " + first}) }()
		}
		mustDo(t, <-done)
		mustDo(t, <-done)
		if content, _ := os.ReadFile(knownHosts); string(content) != "pi-env-test "+first+"\n" {
			t.Fatalf("known hosts %q", content)
		}
		var changed *HostKeyChangedError
		if err := AcceptHostKey(scoped, []string{"pi-env-test " + second}); !errors.As(err, &changed) {
			t.Fatalf("changed key: %#v", err)
		}
		mustDo(t, ForgetHostKey(scoped))
		mustDo(t, AcceptHostKey(scoped, []string{"pi-env-test " + second}))
		if content, _ := os.ReadFile(knownHosts); string(content) != "pi-env-test "+second+"\n" {
			t.Fatalf("known hosts %q", content)
		}
	})

	t.Run("refuses a changed host key", func(t *testing.T) {
		other := filepath.Join(f.root, "other_key")
		if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", other).CombinedOutput(); err != nil {
			t.Fatalf("ssh-keygen: %v %s", err, out)
		}
		public, err := os.ReadFile(other + ".pub")
		mustDo(t, err)
		knownHosts := filepath.Join(f.root, "changed_known_hosts")
		mustDo(t, os.WriteFile(knownHosts, []byte("pi-env-test "+strings.Join(strings.Split(string(public), " ")[:2], " ")+"\n"), 0o600))
		options := f.options()
		options.KnownHostsFile = knownHosts
		var changed *HostKeyChangedError
		if _, _, err := ConnectSSH(ctx, options); !errors.As(err, &changed) {
			t.Fatalf("changed host key: %#v", err)
		}
	})

	t.Run("deploys the daemon a function picks for the detected system", func(t *testing.T) {
		var picked []RemotePlatform
		options := f.options()
		options.Binary = ""
		options.BinaryFor = func(remote RemotePlatform) string {
			picked = append(picked, remote)
			return f.daemon
		}
		connection, remote := SSHConnection(options)
		defer connection.Close()
		env := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: connection, ID: "pi-env:test", Cwd: f.home})
		if result, err := env.RunProgram(ctx, []string{"sh", "-c", "exit 0"}, nil); err != nil || result.ExitCode != 0 {
			t.Fatalf("exec: %+v %v", result, err)
		}
		detected := remote()
		if detected == nil || len(picked) != 1 || picked[0].Platform != detected.Platform || picked[0].Arch != detected.Arch {
			t.Fatalf("picked %+v for %+v", picked, detected)
		}
	})

	t.Run("runs over the application's master connection (ControlPath), needing no credentials of its own", func(t *testing.T) {
		// ssh binds `<path>.<16 random characters>` first; under a deep
		// TMPDIR (macOS's) that passes the 104-byte socket path limit and the
		// master never listens, so the socket gets a short directory of its
		// own.
		socketDir, err := os.MkdirTemp("/tmp", "pi-env-")
		mustDo(t, err)
		defer os.RemoveAll(socketDir)
		controlPath := filepath.Join(socketDir, "m.sock")
		masterTarget := f.target
		masterTarget.ControlPath = controlPath
		args, err := SSHArguments(masterTarget)
		mustDo(t, err)
		master := exec.Command(masterTarget.program(), append([]string{"-M", "-N"}, args...)...)
		mustDo(t, master.Start())
		exited := make(chan struct{})
		go func() {
			_ = master.Wait()
			close(exited)
		}()
		defer func() {
			_ = master.Process.Kill()
			<-exited
		}()
		// The socket must exist: a master that never listens fails here.
		waitFor(t, 4*time.Second, "the master connection's socket", func() bool {
			_, err := os.Stat(controlPath)
			return err == nil
		})
		// No key of its own: only the master's session can sign this
		// connection in.
		muxed := f.options()
		muxed.IdentityFile = filepath.Join(f.root, "no-such-key")
		muxed.ControlPath = controlPath
		connection, _, err := ConnectSSH(ctx, muxed)
		mustDo(t, err)
		connection.Close()
		_ = master.Process.Kill()
		<-exited
		if _, _, err := ConnectSSH(ctx, muxed); err == nil {
			t.Fatal("connected without the master and without a key")
		}
	})

	t.Run("authenticates with the agent key the public identity file names (IdentityAgent)", func(t *testing.T) {
		for _, program := range []string{"ssh-agent", "ssh-add"} {
			if _, err := exec.LookPath(program); err != nil {
				t.Skipf("no %s", program)
			}
		}
		socket := filepath.Join(f.root, "agent.sock")
		agent := exec.Command("ssh-agent", "-D", "-a", socket)
		mustDo(t, agent.Start())
		defer func() {
			_ = agent.Process.Kill()
			_ = agent.Wait()
		}()
		waitFor(t, 2*time.Second, "ssh-agent", func() bool {
			_, err := os.Stat(socket)
			return err == nil
		})
		// The private key reaches the agent on stdin only.
		key, err := os.ReadFile(filepath.Join(f.root, "client_key"))
		mustDo(t, err)
		add := exec.Command("ssh-add", "-q", "-")
		add.Stdin = bytes.NewReader(key)
		add.Env = append(os.Environ(), "SSH_AUTH_SOCK="+socket)
		if out, err := add.CombinedOutput(); err != nil {
			t.Fatalf("ssh-add: %v %s", err, out)
		}
		withAgent := f.options()
		withAgent.IdentityFile = filepath.Join(f.root, "client_key.pub")
		withAgent.IdentityAgent = socket
		connection, _, err := ConnectSSH(ctx, withAgent)
		mustDo(t, err)
		connection.Close()
		// Without the agent the public file alone authenticates nothing.
		noAgent := withAgent
		noAgent.IdentityAgent = filepath.Join(f.root, "no-agent.sock")
		if _, _, err := ConnectSSH(ctx, noAgent); err == nil {
			t.Fatal("authenticated without the agent")
		}
	})

	t.Run("deploys and runs the embedded daemon for this machine", func(t *testing.T) {
		// Not in upstream's test, which deploys the daemon it built: the
		// daemon a Go program ships is the embedded one.
		local, err := localPlatform()
		mustDo(t, err)
		embedded, err := PackagedDaemon(local)
		mustDo(t, err)
		sum := sha256.Sum256(embedded)
		options := f.options()
		options.Binary = ""
		connection, remote, err := ConnectSSH(ctx, options)
		mustDo(t, err)
		defer connection.Close()
		file := filepath.Join(f.tools(), "pi-env-"+hex.EncodeToString(sum[:])[:32])
		deployed, err := os.ReadFile(file)
		if err != nil || !bytes.Equal(deployed, embedded) {
			t.Fatalf("the embedded daemon was not deployed to %s: %v", file, err)
		}
		if remote.Platform != local.Platform || remote.Arch != local.Arch {
			t.Fatalf("remote %+v", remote)
		}
		info, err := connection.Info(ctx)
		mustDo(t, err)
		if info.Version == "" || !info.hasFeature("listFiles") {
			t.Fatalf("hello %+v", info)
		}
		// The other contents' daemon is gone.
		if _, err := os.Stat(filepath.Join(f.tools(), f.deployedName)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("the previous daemon is still there: %v", err)
		}
	})
}

// fakeSSH answers ssh calls n = 0, 1, ... with testdata/ssh/fakessh.sh:
// answers[n] is {exit code, stdout, stderr}.
func fakeSSH(t *testing.T, answers ...[3]string) (target SSHTarget, dir string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fakessh.sh needs a POSIX shell")
	}
	fake, err := filepath.Abs("testdata/ssh/fakessh.sh")
	mustDo(t, err)
	dir = tempDir(t, "pi-env-fakessh-")
	for n, answer := range answers {
		prefix := filepath.Join(dir, itoa(n))
		mustDo(t, os.WriteFile(prefix+".code", []byte(answer[0]), 0o644))
		mustDo(t, os.WriteFile(prefix+".out", []byte(answer[1]), 0o644))
		mustDo(t, os.WriteFile(prefix+".err", []byte(answer[2]), 0o644))
	}
	t.Setenv("FAKE_SSH_DIR", dir)
	return SSHTarget{Host: "gpu-box", SSH: fake, HostKeyAlias: "pi-env-gpu", KnownHostsFile: filepath.Join(dir, "known_hosts")}, dir
}

// sshCall is call n's arguments and stdin.
func sshCall(t *testing.T, dir string, n int) (argv []string, stdin string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, itoa(n)+".argv"))
	if err != nil {
		t.Fatalf("ssh call %d was not made", n)
	}
	argv = strings.Split(string(raw), "\x00")
	data, _ := os.ReadFile(filepath.Join(dir, itoa(n)+".stdin"))
	return argv[:len(argv)-1], string(data)
}

// Ported from upstream's ssh.test.ts "runs the deployed daemon once with
// arguments quoted for the remote shell" (492bd42e5), over the fake ssh: the
// Go daemon has no one-shot subcommand of its own to run.
func TestRunDaemonRunsTheDaemonOnceWithArgumentsQuotedForTheRemoteShell(t *testing.T) {
	target, dir := fakeSSH(t, [3]string{"0", "ran\n", ""}, [3]string{"3", "", "pi-env: unknown command no-such-command\n"})
	linux := RemotePlatform{Platform: "linux", Arch: "x64", Home: "/home/u"}
	file := "/home/u/.pi/mobile/tools/pi-env-0123"
	state := "/tmp/state with 'quotes' and $HOME"
	output, err := RunDaemon(background(), SSHConnectOptions{SSHTarget: target}, linux, file, []string{"status", "--state", state}, &RunDaemonOptions{Stdin: []byte("unused\n")})
	mustDo(t, err)
	if output != "ran\n" {
		t.Fatalf("output %q", output)
	}
	base, err := SSHArguments(target)
	mustDo(t, err)
	argv, stdin := sshCall(t, dir, 0)
	want := append(append([]string(nil), base...), `'/home/u/.pi/mobile/tools/pi-env-0123' 'status' '--state' '/tmp/state with '\''quotes'\'' and $HOME'`)
	if !reflect.DeepEqual(argv, want) || stdin != "unused\n" {
		t.Fatalf("ssh %q with stdin %q,\nwant %q with unused", argv, stdin, want)
	}

	_, err = RunDaemon(background(), SSHConnectOptions{SSHTarget: target, LoginShell: true}, linux, file, []string{"no-such-command"}, nil)
	var sshErr *SSHError
	if !errors.As(err, &sshErr) || sshErr.Message != "ssh gpu-box failed with exit code 3: pi-env: unknown command no-such-command" {
		t.Fatalf("%#v", err)
	}
	argv, stdin = sshCall(t, dir, 1)
	if last := argv[len(argv)-1]; last != `exec "$SHELL" -lc 'exec "$0" "$@"' '/home/u/.pi/mobile/tools/pi-env-0123' 'no-such-command'` || stdin != "" {
		t.Fatalf("login shell command %q with stdin %q", last, stdin)
	}
}

func TestRunDaemonPassesPlainWordsToWindowsShellsAndRefusesOthers(t *testing.T) {
	target, dir := fakeSSH(t, [3]string{"0", "ok\r\n", ""}, [3]string{"0", "ok\r\n", ""})
	powershell := RemotePlatform{Platform: "windows", Arch: "x64", Shell: "powershell"}
	args := []string{"install", "--code=AB-12", "--relay=wss://r.example/a+b@c:1", "x_y.z"}
	_, err := RunDaemon(background(), SSHConnectOptions{SSHTarget: target}, powershell, `C:\Users\u\.pi\mobile\tools\pi-env-0123.exe`, args, nil)
	mustDo(t, err)
	argv, _ := sshCall(t, dir, 0)
	if last := argv[len(argv)-1]; last != `& 'C:\Users\u\.pi\mobile\tools\pi-env-0123.exe' install --code=AB-12 --relay=wss://r.example/a+b@c:1 x_y.z` {
		t.Fatalf("powershell command %q", last)
	}
	cmd := RemotePlatform{Platform: "windows", Arch: "x64", Shell: "cmd"}
	_, err = RunDaemon(background(), SSHConnectOptions{SSHTarget: target}, cmd, `C:\Program Files\pi-env.exe`, []string{"status"}, nil)
	mustDo(t, err)
	argv, _ = sshCall(t, dir, 1)
	if last := argv[len(argv)-1]; last != `"C:\Program Files\pi-env.exe" status` {
		t.Fatalf("cmd command %q", last)
	}

	for _, bad := range []string{`C:\state dir`, "a'b", "", "$HOME", "a;b"} {
		_, err = RunDaemon(background(), SSHConnectOptions{SSHTarget: target}, powershell, `C:\pi-env.exe`, []string{"status", bad}, nil)
		var sshErr *SSHError
		if !errors.As(err, &sshErr) || sshErr.Message != "Arguments must be plain words on Windows" || sshErr.ExitCode != nil || sshErr.Stderr != "" {
			t.Fatalf("argument %q: %#v", bad, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "2.argv")); err == nil {
		t.Fatal("a refused run called ssh")
	}
}

func TestRunDaemonTimesOut(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a POSIX shell")
	}
	script := filepath.Join(tempDir(t, "pi-env-slowssh-"), "ssh")
	mustDo(t, os.WriteFile(script, []byte("#!/bin/sh\nexec sleep 5\n"), 0o755))
	started := time.Now()
	_, err := RunDaemon(background(), SSHConnectOptions{SSHTarget: SSHTarget{Host: "gpu-box", SSH: script, HostKeyAlias: "pi-env-gpu", KnownHostsFile: filepath.Join(filepath.Dir(script), "known_hosts")}}, RemotePlatform{Platform: "linux"}, "/pi-env", nil, &RunDaemonOptions{Timeout: 200 * time.Millisecond})
	var sshErr *SSHError
	if !errors.As(err, &sshErr) || sshErr.Message != "ssh gpu-box did not finish within 0.2 s: " {
		t.Fatalf("%#v", err)
	}
	if elapsed := time.Since(started); elapsed > 3*time.Second {
		t.Fatalf("took %v", elapsed)
	}
}

// slowSSH is an ssh that writes stderr, never answers and takes a moment to
// exit when stopped: it creates ready once it runs, and exited just before it
// exits.
func slowSSH(t *testing.T, stderr string) (target SSHTarget, ready, exited string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("needs a POSIX shell")
	}
	dir := tempDir(t, "pi-env-ssh-stop-")
	ready, exited = filepath.Join(dir, "ready"), filepath.Join(dir, "exited")
	script := "#!/bin/sh\n" +
		"trap 'sleep 0.3; touch " + quotePosix(exited) + "; kill $!; exit 143' TERM\n" +
		"printf %s " + quotePosix(stderr) + " >&2\n" +
		"sleep 30 &\n" +
		"touch " + quotePosix(ready) + "\n" +
		"wait\n"
	program := filepath.Join(dir, "ssh")
	mustDo(t, os.WriteFile(program, []byte(script), 0o755))
	return SSHTarget{Host: "example.invalid", SSH: program, HostKeyAlias: "pi-env-stop", KnownHostsFile: filepath.Join(dir, "known_hosts")}, ready, exited
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Upstream's ssh.test.ts "closing an SSH connection while it starts"
// (d1e8cced2).
func TestClosingAnSSHConnectionWhileItStartsStopsTheDetectionsSSHAndReturnsOnceItExited(t *testing.T) {
	target, ready, exited := slowSSH(t, "")
	connection, _ := SSHConnection(SSHConnectOptions{SSHTarget: target})
	starting := make(chan error, 1)
	go func() {
		_, err := connection.Info(background())
		starting <- err
	}()
	waitFor(t, 5*time.Second, "ssh to run", func() bool { return exists(ready) })
	connection.Close()
	if !exists(exited) {
		t.Fatal("Close returned before the detection's ssh exited")
	}
	if err := <-starting; err == nil || err.Error() != "Connection closed" {
		t.Fatalf("%v, want Connection closed", err)
	}
}

// An ssh its context stopped fails once it exited, with what it had said,
// as upstream's runSsh rejects for an aborted signal (d1e8cced2).
func TestRunDaemonStoppedByItsContextFailsOnceSSHExited(t *testing.T) {
	target, ready, exited := slowSSH(t, "connecting\n")
	ctx, cancel := context.WithCancel(background())
	defer cancel()
	go func() {
		for !exists(ready) {
			time.Sleep(10 * time.Millisecond)
		}
		cancel()
	}()
	linux := RemotePlatform{Platform: "linux"}
	_, err := RunDaemon(ctx, SSHConnectOptions{SSHTarget: target}, linux, "/pi-env", nil, nil)
	var sshErr *SSHError
	if !errors.As(err, &sshErr) || sshErr.Message != "ssh example.invalid was stopped" || sshErr.ExitCode != nil || sshErr.Stderr != "connecting\n" {
		t.Fatalf("%#v", err)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("%v does not wrap context.Canceled", err)
	}
	if !exists(exited) {
		t.Fatal("RunDaemon returned before ssh exited")
	}
	// Stopped already: ssh does not run, and it said nothing.
	_, err = RunDaemon(ctx, SSHConnectOptions{SSHTarget: target}, linux, "/pi-env", nil, nil)
	if !errors.As(err, &sshErr) || sshErr.Message != "ssh example.invalid was stopped" || sshErr.Stderr != "" {
		t.Fatalf("%#v", err)
	}
}

// A timed-out ssh fails once it exited (upstream d1e8cced2's fix).
func TestRunDaemonTimingOutFailsOnceSSHExited(t *testing.T) {
	target, _, exited := slowSSH(t, "slow\n")
	_, err := RunDaemon(background(), SSHConnectOptions{SSHTarget: target}, RemotePlatform{Platform: "linux"}, "/pi-env", nil, &RunDaemonOptions{Timeout: 200 * time.Millisecond})
	var sshErr *SSHError
	if !errors.As(err, &sshErr) || sshErr.Message != "ssh example.invalid did not finish within 0.2 s: slow" || sshErr.Stderr != "slow\n" {
		t.Fatalf("%#v", err)
	}
	if !exists(exited) {
		t.Fatal("RunDaemon returned before ssh exited")
	}
}

// Ported from upstream's ssh.test.ts "detecting a remote system"
// (0a8915c92): the probe's answer is a trust boundary, and a fake ssh answers
// as a remote system would.

// probeAnswer is what the fake ssh prints for the POSIX probe and for the
// PowerShell (Windows) probe; nil fails that probe.
type probeAnswer struct{ posix, windows []string }

// withRemote is a target whose ssh answers the POSIX probe, else (Windows)
// the PowerShell probe, with answer, and echo %OS% as cmd.exe does.
func withRemote(t *testing.T, answer probeAnswer) SSHTarget {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake ssh needs a POSIX shell")
	}
	dir := tempDir(t, "pi-env-ssh-probe-")
	lines := func(probe []string) string {
		if probe == nil {
			return "exit 1"
		}
		quoted := make([]string, len(probe))
		for i, line := range probe {
			quoted[i] = "'" + line + "'"
		}
		return `printf '%s\n' ` + strings.Join(quoted, " ")
	}
	script := strings.Join([]string{
		"#!/bin/sh",
		"for last; do :; done",
		`case "$last" in`,
		`"echo %OS%") echo Windows_NT ;;`,
		"powershell*) " + lines(answer.windows) + " ;;",
		`"sh -c "*) ` + lines(answer.posix) + " ;;",
		"*) exit 1 ;;",
		"esac",
		"",
	}, "\n")
	ssh := filepath.Join(dir, "ssh")
	mustDo(t, os.WriteFile(ssh, []byte(script), 0o755))
	return SSHTarget{Host: "probe.invalid", KnownHostsFile: filepath.Join(dir, "known_hosts"), HostKeyAlias: "probe", SSH: ssh}
}

func linuxProbe(home string) probeAnswer {
	return probeAnswer{posix: []string{"PI-ENV-PROBE", "Linux", "x86_64", "GNU/Linux", home, "-", "-"}}
}

func windowsProbeAnswer(home, localAppData string) probeAnswer {
	return probeAnswer{windows: []string{"PI-ENV-PROBE", "Windows", "X64", "-", home, "-", "-", localAppData}}
}

func TestDetectPlatformTakesTheDataFolder(t *testing.T) {
	for _, c := range []struct {
		name     string
		answer   probeAnswer
		dataHome string
	}{
		{"Windows: an absolute LOCALAPPDATA", windowsProbeAnswer(`C:\Users\ada`, `D:\Local`), `D:\Local`},
		{"Windows: a LOCALAPPDATA with &, which cmd.exe interprets", windowsProbeAnswer(`C:\Users\ada`, `D:\a&b`), ""},
		{"Windows: a LOCALAPPDATA with %, which cmd.exe expands", windowsProbeAnswer(`C:\Users\ada`, `D:\100%`), ""},
		{"Windows: a relative LOCALAPPDATA", windowsProbeAnswer(`C:\Users\ada`, "Local"), ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			remote, err := DetectPlatform(background(), withRemote(t, c.answer))
			mustDo(t, err)
			if remote.DataHome != c.dataHome {
				t.Fatalf("DataHome %q, want %q", remote.DataHome, c.dataHome)
			}
		})
	}
}

func TestDetectPlatformRefusesTheHome(t *testing.T) {
	for _, c := range []struct {
		name   string
		answer probeAnswer
		home   string
	}{
		{"Linux: an empty home", linuxProbe(""), `""`},
		{"macOS: a relative home", probeAnswer{posix: []string{"PI-ENV-PROBE", "Darwin", "arm64", "-", "home", "-", "-", "-"}}, `"home"`},
		{"Windows: a relative home", windowsProbeAnswer(`Users\ada`, "-"), `"Users\\ada"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := DetectPlatform(background(), withRemote(t, c.answer))
			if want := "probe.invalid reported no usable home directory: " + c.home; err == nil || err.Error() != want {
				t.Fatalf("%v, want %s", err, want)
			}
		})
	}
}

func TestRunDaemonRefusesToStartADaemonAtAPathCmdExeWouldInterpret(t *testing.T) {
	target := withRemote(t, windowsProbeAnswer(`C:\Users\a&b`, "-"))
	remote, err := DetectPlatform(background(), target)
	mustDo(t, err)
	if remote.Platform != "windows" || remote.Shell != "cmd" {
		t.Fatalf("remote %+v", remote)
	}
	_, err = RunDaemon(background(), SSHConnectOptions{SSHTarget: target}, remote, RemoteToolsDir(remote)+`\pi-env-0.exe`, []string{"status"}, nil)
	if want := `cmd.exe cannot start pi-env at "C:\\Users\\a&b\\AppData\\Local\\Pi\\Tools\\pi-env-0.exe": the path has characters it interprets`; err == nil || err.Error() != want {
		t.Fatalf("%v, want %s", err, want)
	}
}

func TestSSHArgumentsWinOverAConfigurationThatWeakensTrustOrAuthentication(t *testing.T) {
	if _, err := exec.LookPath("ssh"); err != nil {
		t.Skip("no ssh")
	}
	dir := tempDir(t, "pi-env-ssh-g-")
	config := filepath.Join(dir, "config")
	mustDo(t, os.WriteFile(config, []byte(strings.Join([]string{
		"Host box",
		"  KnownHostsCommand /bin/echo pin",
		"  VerifyHostKeyDNS yes",
		"  UpdateHostKeys yes",
		"  GlobalKnownHostsFile /etc/ssh/other",
		"  UserKnownHostsFile /tmp/other",
		"  StrictHostKeyChecking no",
		"  IdentityAgent /tmp/user-agent.sock",
		"  PreferredAuthentications password",
		"  GSSAPIAuthentication yes",
		"  HostbasedAuthentication yes",
		"  PKCS11Provider /lib/p11.so",
		"  AddKeysToAgent yes",
		"",
	}, "\n")), 0o644))
	target := SSHTarget{
		Host:           "box",
		ConfigFile:     config,
		KnownHostsFile: filepath.Join(dir, "known_hosts"),
		HostKeyAlias:   "pi-env-box",
		IdentityFile:   filepath.Join(dir, "key.pub"),
		IdentityAgent:  filepath.Join(dir, "agent.sock"),
	}
	args, err := SSHArguments(target)
	mustDo(t, err)
	// -G prints the options ssh would use and connects nowhere.
	printed, err := exec.Command("ssh", append([]string{"-G"}, args...)...).Output()
	mustDo(t, err)
	effective := map[string][]string{}
	for _, line := range strings.Split(string(printed), "\n") {
		key, value, _ := strings.Cut(line, " ")
		if key != "" {
			effective[key] = append(effective[key], value)
		}
	}
	got := map[string][]string{}
	for _, key := range []string{"stricthostkeychecking", "userknownhostsfile", "globalknownhostsfile", "knownhostscommand",
		"verifyhostkeydns", "updatehostkeys", "identityagent", "preferredauthentications", "gssapiauthentication",
		"hostbasedauthentication", "pkcs11provider", "addkeystoagent"} {
		if values, ok := effective[key]; ok {
			got[key] = values
		}
	}
	want := map[string][]string{
		"stricthostkeychecking":    {"true"},
		"userknownhostsfile":       {target.KnownHostsFile},
		"globalknownhostsfile":     {"none"},
		"verifyhostkeydns":         {"false"},
		"updatehostkeys":           {"false"},
		"identityagent":            {target.IdentityAgent},
		"preferredauthentications": {"publickey"},
		"gssapiauthentication":     {"no"},
		"hostbasedauthentication":  {"no"},
		"addkeystoagent":           {"false"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("effective options\n got %q\nwant %q", got, want)
	}
}

func TestSSHArgumentsPassTheIdentityAgentQuotedAfterTheIdentityFile(t *testing.T) {
	args, err := SSHArguments(SSHTarget{Host: "box", KnownHostsFile: "/k", HostKeyAlias: "pi-env-box",
		IdentityFile: "/keys/box.pub", IdentityAgent: "/run/agent 100%.sock"})
	mustDo(t, err)
	agent := slices.Index(args, `IdentityAgent="/run/agent 100%%.sock"`)
	if agent == -1 || agent < slices.Index(args, "IdentitiesOnly=yes") {
		t.Fatalf("arguments %q", args)
	}
	if _, err := SSHArguments(SSHTarget{Host: "box", KnownHostsFile: "/k", HostKeyAlias: "a", IdentityAgent: `/a"b`}); err == nil || err.Error() != `Invalid identity agent: "/a\"b"` {
		t.Fatalf("a quote in the identity agent: %v", err)
	}
}
