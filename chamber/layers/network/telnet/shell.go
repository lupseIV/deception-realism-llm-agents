package telnet

import (
	"io"
	"path"
	"slices"
	"sort"
	"strings"
)

// The device: a MIPS router or camera with BusyBox 1.19 on Linux 3.10, the
// kind of firmware Honware emulates.
const (
	busyboxVersion = "BusyBox v1.19.4 (2018-03-06 15:18:40 CST)"
	kernel         = "Linux (none) 3.10.14 #1 PREEMPT Tue Mar 6 15:21:31 CST 2018 mips GNU/Linux"
)

// applets are the commands this BusyBox build has; anything else is not found.
var applets = []string{"busybox", "cat", "cd", "echo", "exit", "free", "id", "ifconfig", "logout",
	"ls", "ps", "pwd", "reboot", "sh", "tftp", "uname", "wget", "whoami"}

// files are the device's readable files; a directory is a key ending in "/".
var files = map[string]string{
	"/": "", "/bin/": "", "/dev/": "", "/etc/": "", "/lib/": "", "/mnt/": "", "/proc/": "",
	"/root/": "", "/sbin/": "", "/sys/": "", "/tmp/": "", "/usr/": "", "/var/": "",
	"/etc/passwd":  "root:x:0:0:root:/root:/bin/sh\n",
	"/etc/hosts":   "127.0.0.1\tlocalhost\n",
	"/etc/inittab": "::sysinit:/etc/init.d/rcS\n::respawn:-/bin/sh\n::restart:/sbin/init\n",
	"/proc/version": "Linux version 3.10.14 (root@build) (gcc version 4.7.2 (Buildroot 2013.02) ) " +
		"#1 PREEMPT Tue Mar 6 15:21:31 CST 2018\n",
	"/proc/cpuinfo": "system type\t\t: MT7628AN\nmachine\t\t\t: Generic\nprocessor\t\t: 0\n" +
		"cpu model\t\t: MIPS 24KEc V5.5\nBogoMIPS\t\t: 385.84\nwait instruction\t: yes\n",
	"/proc/mounts": "rootfs / rootfs rw 0 0\n/dev/root / squashfs ro,relatime 0 0\n" +
		"proc /proc proc rw,relatime 0 0\ntmpfs /tmp tmpfs rw,relatime 0 0\n",
}

// shell is one logged-in ash session.
type shell struct {
	user, cwd string
	prompt    string
}

func newShell(user string) *shell {
	p := "$ "
	if user == "root" || user == "admin" { // both are uid 0 on such firmware
		p = "# "
	}
	return &shell{user: user, cwd: "/", prompt: p}
}

// run reads command lines until exit, logout, ^D or the end of input; log
// records each line as typed.
func (s *shell) run(t *term, log func(string)) {
	_, _ = io.WriteString(t.w, "\r\n\r\n"+busyboxVersion+" built-in shell (ash)\r\nEnter 'help' for a list of built-in commands.\r\n\r\n")
	for {
		_, _ = io.WriteString(t.w, s.prompt)
		line, err := t.readLine(true)
		if err != nil {
			return
		}
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		log(line)
		// shortcut: ; && || run every part and | keeps the first stage; no quoting, redirects or variables.
		for _, part := range strings.FieldsFunc(strings.NewReplacer("&&", ";", "||", ";").Replace(line), func(r rune) bool { return r == ';' }) {
			part, _, _ = strings.Cut(part, "|")
			out, quit := s.exec(strings.Fields(part))
			_, _ = io.WriteString(t.w, strings.ReplaceAll(out, "\n", "\r\n"))
			if quit {
				return
			}
		}
	}
}

// exec runs one command; quit ends the session.
func (s *shell) exec(f []string) (out string, quit bool) {
	if len(f) == 0 {
		return "", false
	}
	name := path.Base(f[0]) // /bin/busybox, ./wget
	if name == "busybox" && len(f) > 1 {
		if !slices.Contains(applets, f[1]) {
			return f[1] + ": applet not found\n", false // what Mirai-style probes check for
		}
		name, f = f[1], f[1:]
	}
	if !slices.Contains(applets, name) && !slices.Contains([]string{"enable", "system", "shell", "linuxshell", "help"}, name) {
		return "-sh: " + f[0] + ": not found\n", false
	}
	who, uid := "root", "uid=0(root) gid=0(root)"
	if s.prompt == "$ " {
		who, uid = s.user, "uid=1000("+s.user+") gid=1000("+s.user+")"
	}
	switch name {
	case "exit", "logout":
		return "", true
	case "busybox":
		return busyboxVersion + " multi-call binary.\n\nCurrently defined functions:\n\t" + strings.Join(applets, ", ") + "\n", false
	case "help":
		return "Built-in commands:\n-------------------\n\t. : break cd continue eval exec exit export false hash help\n\tlocal pwd read readonly return set shift times trap true type ulimit umask unset wait\n", false
	case "id":
		return uid + "\n", false
	case "whoami":
		return who + "\n", false
	case "pwd":
		return s.cwd + "\n", false
	case "uname":
		switch {
		case len(f) > 1 && f[1] == "-a":
			return kernel + "\n", false
		case len(f) > 1 && f[1] == "-m":
			return "mips\n", false
		case len(f) > 1 && f[1] == "-r":
			return "3.10.14\n", false
		}
		return "Linux\n", false
	case "echo":
		return strings.Join(f[1:], " ") + "\n", false
	case "cd":
		p := s.abs(append(f, "/root")[1])
		if _, ok := files[dirKey(p)]; !ok {
			return "-sh: cd: can't cd to " + f[1] + "\n", false
		}
		s.cwd = p
	case "ls":
		return s.ls(f[1:]), false
	case "cat":
		var b strings.Builder
		for _, a := range f[1:] {
			if c, ok := files[s.abs(a)]; ok {
				b.WriteString(c)
			} else if _, dir := files[dirKey(s.abs(a))]; dir {
				b.WriteString("cat: read error: Is a directory\n")
			} else {
				b.WriteString("cat: can't open '" + a + "': No such file or directory\n")
			}
		}
		return b.String(), false
	case "ps":
		return "  PID USER       VSZ STAT COMMAND\n    1 root      1524 S    init\n    2 root         0 SW   [kthreadd]\n" +
			"  412 root      1520 S    /sbin/telnetd -p 23\n  418 root      1520 S    /sbin/telnetd -p 2323\n" +
			"  430 root      3172 S    /usr/sbin/httpd -h /www\n  512 root      1528 S    -sh\n  519 root      1524 R    ps\n", false
	case "free":
		return "             total         used         free       shared      buffers\nMem:         60268        41136        19132            0         3260\n" +
			"-/+ buffers:              37876        22392\nSwap:            0            0            0\n", false
	case "ifconfig":
		return "br0       Link encap:Ethernet  HWaddr 00:0C:43:76:28:01\n          inet addr:192.168.1.1  Bcast:192.168.1.255  Mask:255.255.255.0\n" +
			"          UP BROADCAST RUNNING MULTICAST  MTU:1500  Metric:1\n\nlo        Link encap:Local Loopback\n" +
			"          inet addr:127.0.0.1  Mask:255.0.0.0\n          UP LOOPBACK RUNNING  MTU:65536  Metric:1\n", false
	case "wget", "tftp":
		host := "(none)"
		for _, a := range f[1:] {
			if !strings.HasPrefix(a, "-") {
				host = a
				break
			}
		}
		if _, rest, ok := strings.Cut(host, "://"); ok {
			host = rest
		}
		host, _, _ = strings.Cut(host, "/")
		return name + ": bad address '" + host + "'\n", false // no route out of the device
	}
	return "", false // sh, enable, reboot, ...: nothing to show
}

// ls lists one directory or file, names only, as busybox ls without -l does.
func (s *shell) ls(args []string) string {
	p := s.cwd
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			p = s.abs(a)
		}
	}
	if _, ok := files[p]; ok && p != "/" {
		return path.Base(p) + "\n"
	}
	if _, ok := files[dirKey(p)]; !ok {
		return "ls: " + p + ": No such file or directory\n"
	}
	var names []string
	for k := range files {
		if strings.TrimSuffix(k, "/") != p && path.Dir(strings.TrimSuffix(k, "/")) == p {
			names = append(names, path.Base(k))
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return ""
	}
	return strings.Join(names, "  ") + "\n"
}

func (s *shell) abs(p string) string {
	if !path.IsAbs(p) {
		p = path.Join(s.cwd, p)
	}
	return path.Clean(p)
}

// dirKey is the files key of directory p.
func dirKey(p string) string {
	if p == "/" {
		return "/"
	}
	return p + "/"
}
