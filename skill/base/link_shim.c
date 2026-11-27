/* link2copy.c - shim LD_PRELOAD para filesystems que no soportan hard links.
 *
 * Problema: los Volumes de Modal son filesystems de red sin soporte
 * de hard links. Programas que crean snapshots con link() (por ejemplo
 * neo-tts/Piper al crear voice-snapshot.ckpt) fallan con EPERM
 * ("Operation not permitted").
 *
 * Este shim intercepta link() y linkat(): primero intenta el hard link real;
 * si el filesystem lo rechaza (EPERM, EOPNOTSUPP, EXDEV o EINVAL), copia el
 * contenido del archivo en su lugar. El resultado es el mismo archivo con
 * otro nombre; solo se pierde que ambos nombres compartan el mismo inodo
 * (un snapshot no necesita eso: es una copia de referencia).
 *
 * Se compila en la imagen de Modal (gcc) y se activa con LD_PRELOAD
 * (ver modal_base_image.py, base_image()).
 * Si el binario fuera 100% estatico, LD_PRELOAD se ignora en silencio y el
 * error seguiria; en ese caso el workaround sigue siendo el `cp` manual.
 */
#define _GNU_SOURCE
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <sys/stat.h>
#include <unistd.h>

static int copy_fd(int src_fd, int dst_fd) {
    char buf[1024 * 1024];
    ssize_t n;
    while ((n = read(src_fd, buf, sizeof(buf))) > 0) {
        char *p = buf;
        while (n > 0) {
            ssize_t w = write(dst_fd, p, (size_t)n);
            if (w < 0) return -1;
            p += w;
            n -= w;
        }
    }
    return n < 0 ? -1 : 0;
}

static int copy_file_at(int olddirfd, const char *oldpath,
                        int newdirfd, const char *newpath) {
    int src = openat(olddirfd, oldpath, O_RDONLY);
    if (src < 0) return -1;
    struct stat st;
    if (fstat(src, &st) < 0) {
        int e = errno;
        close(src);
        errno = e;
        return -1;
    }
    int dst = openat(newdirfd, newpath, O_WRONLY | O_CREAT | O_EXCL,
                     st.st_mode & 07777);
    if (dst < 0) {
        int e = errno;
        close(src);
        errno = e;
        return -1;
    }
    if (copy_fd(src, dst) < 0) {
        int e = errno;
        close(src);
        close(dst);
        unlinkat(newdirfd, newpath, 0);
        errno = e;
        return -1;
    }
    /* Conservar permisos por si openat aplico una umask distinta. */
    fchmod(dst, st.st_mode & 07777);
    close(src);
    if (close(dst) < 0) {
        unlinkat(newdirfd, newpath, 0);
        return -1;
    }
    return 0;
}

int link(const char *oldpath, const char *newpath) {
    static int (*real_link)(const char *, const char *) = NULL;
    if (!real_link) real_link = dlsym(RTLD_NEXT, "link");
    if (real_link(oldpath, newpath) == 0) return 0;
    int e = errno;
    if (e == EPERM || e == EOPNOTSUPP || e == EXDEV || e == EINVAL) {
        /* Filesystem sin hard links: copiar en su lugar. */
        if (copy_file_at(AT_FDCWD, oldpath, AT_FDCWD, newpath) == 0) return 0;
        return -1; /* errno ya lo puso copy_file_at */
    }
    errno = e;
    return -1;
}

int linkat(int olddirfd, const char *oldpath, int newdirfd,
           const char *newpath, int flags) {
    static int (*real_linkat)(int, const char *, int, const char *, int) = NULL;
    if (!real_linkat) real_linkat = dlsym(RTLD_NEXT, "linkat");
    if (real_linkat(olddirfd, oldpath, newdirfd, newpath, flags) == 0) return 0;
    int e = errno;
    if (e == EPERM || e == EOPNOTSUPP || e == EXDEV || e == EINVAL) {
        if (copy_file_at(olddirfd, oldpath, newdirfd, newpath) == 0) return 0;
        return -1; /* errno ya lo puso copy_file_at */
    }
    errno = e;
    return -1;
}
