// login_tty_helper.c - Helper to call login_tty() for glide
// Compile: gcc -o login_tty_helper login_tty_helper.c -lutil
//
// Usage: login_tty_helper <pts_path> <command> [args...]
//
// This helper is needed because Go's Setctty doesn't fully replicate
// login_tty() behavior, particularly for /dev/tty access.

#define _XOPEN_SOURCE 600
#include <stdlib.h>
#include <unistd.h>
#include <stdio.h>
#include <fcntl.h>
#include <sys/ioctl.h>
#include <termios.h>
#include <utmp.h>

int main(int argc, char *argv[], char *envp[]) {
    if (argc < 3) {
        fprintf(stderr, "Usage: %s <pts_path> <command> [args...]\n", argv[0]);
        return 1;
    }

    const char *pts_path = argv[1];

    // Open the PTY slave
    int fd = open(pts_path, O_RDWR);
    if (fd < 0) {
        perror("open pts");
        return 1;
    }

    // Call login_tty to set up the controlling terminal
    // This does: setsid() + ioctl(TIOCSCTTY) + dup2(0,1,2) + close(fd)
    if (login_tty(fd) < 0) {
        perror("login_tty");
        return 1;
    }

    // Execute the actual shell command
    execve(argv[2], &argv[2], envp);

    // If we get here, exec failed
    perror("execve");
    return 1;
}
