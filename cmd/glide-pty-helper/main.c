// glide-pty-helper: A helper program to properly set up controlling terminal
// This calls login_tty() which Go cannot do between fork() and exec()
//
// Usage: glide-pty-helper <slave_fd> <command> [args...]
//
// This program is executed by glide as a wrapper around the user's shell
// to ensure /dev/tty is properly readable and writable.

#define _XOPEN_SOURCE 600
#include <stdlib.h>
#include <stdio.h>
#include <unistd.h>
#include <pty.h>
#include <utmp.h>

int main(int argc, char *argv[]) {
    if (argc < 3) {
        fprintf(stderr, "Usage: %s <slave_fd> <command> [args...]\n", argv[0]);
        return 1;
    }
    
    int slave_fd = atoi(argv[1]);
    
    // Call login_tty to properly set up the controlling terminal
    // This makes /dev/tty readable and writable
    if (login_tty(slave_fd) != 0) {
        perror("login_tty");
        return 1;
    }
    
    // Execute the actual shell/command
    execvp(argv[2], &argv[2]);
    
    // If we reach here, exec failed
    perror("execvp");
    return 1;
}
