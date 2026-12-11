/* Native macOS app for the CUPS Web UI USB test installer. */
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <limits.h>
#include <signal.h>
#include <spawn.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/wait.h>
#include <unistd.h>

typedef void *Obj;
typedef void *Sel;
typedef void (*Method)(void);
static Obj (*class_named)(const char *);
static Sel (*selector)(const char *);
static void *msg;
static Obj app;
static pid_t server;
static char binary[PATH_MAX];
static int mock;
extern char **environ;
extern int _NSGetExecutablePath(char *, uint32_t *);

#define CALL(R, ...) ((R (*)(Obj, Sel, ##__VA_ARGS__))msg)
#define GET(o,s) CALL(Obj)(o,selector(s))
#define SET(o,s,v) CALL(void,Obj)(o,selector(s),v)
static Obj string(const char *s) {
    return CALL(Obj,const char *)(class_named("NSString"),selector("stringWithUTF8String:"),s);
}
static void stop_server(void) {
    if (server <= 0) return;
    int status;
    pid_t result;
    do { result = waitpid(server, &status, WNOHANG); } while (result < 0 && errno == EINTR);
    if (result == 0) (void)kill(server, SIGTERM);
    server = 0;
}
static unsigned long should_terminate(Obj self, Sel cmd, Obj sender) {
    (void)self; (void)cmd; (void)sender;
    stop_server();
    return 1; /* NSTerminateNow: never wait for the web server in the quit handler. */
}
static void poll_server(Obj self, Sel cmd, Obj timer) {
    (void)self; (void)cmd;
    if (server <= 0) return;
    if (waitpid(server, NULL, WNOHANG) != server) return;
    server = 0;
    CALL(void)(timer,selector("invalidate"));
    SET(app,"terminate:",NULL);
}
static void did_finish(Obj self, Sel cmd, Obj note) {
    (void)cmd; (void)note;
    Obj bar = GET(class_named("NSMenu"),"new");
    Obj item = GET(class_named("NSMenuItem"),"new");
    Obj menu = GET(class_named("NSMenu"),"new");
    Obj quit = CALL(Obj,Obj,Sel,Obj)(menu,selector("addItemWithTitle:action:keyEquivalent:"),
                                       string("Quit CUPS Web UI"),selector("terminate:"),string("q"));
    SET(quit,"setTarget:",app);
    SET(item,"setSubmenu:",menu);
    SET(bar,"addItem:",item);
    SET(app,"setMainMenu:",bar);

    char *args[] = { binary, "-open", mock ? "-mock" : NULL, NULL };
    posix_spawn_file_actions_t actions;
    int rc = posix_spawn_file_actions_init(&actions);
    if (rc == 0) {
        /* Keep the upstream session token out of logs. */
        rc = posix_spawn_file_actions_addopen(&actions, STDOUT_FILENO, "/dev/null", O_WRONLY, 0);
        if (rc == 0) rc = posix_spawn_file_actions_adddup2(&actions, STDOUT_FILENO, STDERR_FILENO);
        if (rc == 0) rc = posix_spawn(&server, binary, &actions, NULL, args, environ);
        posix_spawn_file_actions_destroy(&actions);
    }
    if (rc != 0) {
        fprintf(stderr, "CUPS Web UI could not launch its bundled server: %s\n", strerror(rc));
        SET(app,"terminate:",NULL);
        return;
    }
    CALL(Obj,double,Obj,Sel,Obj,signed char)(class_named("NSTimer"),
       selector("scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:"),
       0.5,self,selector("pollServer:"),NULL,1);
}
int main(int argc, char **argv) {
    for (int i=1; i<argc; ++i) if (strcmp(argv[i],"--mock")==0) mock=1;
    char path[PATH_MAX], absolute[PATH_MAX];
    uint32_t n=sizeof(path);
    if (_NSGetExecutablePath(path,&n)!=0 || !realpath(path,absolute)) return 1;
    char *slash=strrchr(absolute,'/');
    if (!slash) return 1;
    *slash=0;
    if (snprintf(binary,sizeof(binary),"%s/cups-webui",absolute)>=(int)sizeof(binary)) return 1;

    void *objc=dlopen("/usr/lib/libobjc.A.dylib",RTLD_NOW|RTLD_GLOBAL);
    if (!objc || !dlopen("/System/Library/Frameworks/AppKit.framework/AppKit",RTLD_NOW|RTLD_GLOBAL)) return 1;
    class_named=dlsym(objc,"objc_getClass");
    selector=dlsym(objc,"sel_registerName");
    msg=dlsym(objc,"objc_msgSend");
    Obj (*alloc_class)(Obj,const char *,size_t)=dlsym(objc,"objc_allocateClassPair");
    signed char (*add_method)(Obj,Sel,Method,const char *)=dlsym(objc,"class_addMethod");
    void (*register_class)(Obj)=dlsym(objc,"objc_registerClassPair");
    if (!class_named||!selector||!msg||!alloc_class||!add_method||!register_class) return 1;
    Obj pool=GET(class_named("NSAutoreleasePool"),"new");
    Obj cls=alloc_class(class_named("NSObject"),"ByteDevCUPSAppDelegate",0);
    if (!cls ||
        !add_method(cls,selector("applicationDidFinishLaunching:"),(Method)did_finish,"v@:@") ||
        !add_method(cls,selector("applicationShouldTerminate:"),(Method)should_terminate,"Q@:@") ||
        !add_method(cls,selector("pollServer:"),(Method)poll_server,"v@:@")) return 1;
    register_class(cls);
    Obj delegate=GET(cls,"new");
    app=GET(class_named("NSApplication"),"sharedApplication");
    if (!app || !delegate) return 1;
    CALL(signed char,long)(app,selector("setActivationPolicy:"),0L);
    SET(app,"setDelegate:",delegate);
    atexit(stop_server);
    CALL(void)(app,selector("run"));
    CALL(void)(pool,selector("drain"));
    return 0;
}
