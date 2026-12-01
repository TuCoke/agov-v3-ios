#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <sys/stat.h>
#include <fcntl.h>
#include <sys/wait.h>
#include <poll.h>
#include <libgen.h> 
#include <errno.h>
#include <stdint.h>
#include <time.h>
#include <limits.h>
#include <sys/prctl.h>
#include <sys/system_properties.h>
#include "res_.h"  
#include "miniz.h" 

// ZIP格式常量
#define ZIP_CENTRAL_DIR_HEADER_SIG 0x02014b50
#define ZIP_LOCAL_DIR_HEADER_SIG 0x04034b50
#define ZIP_LOCAL_DIR_HEADER_SIZE 30
#define ZIP_CENTRAL_DIR_HEADER_SIZE 46

// ZIP压缩方法常量
#define ZIP_METHOD_DEFLATE 8

// 从ZIP查找终止中央目录位置
static uint32_t find_end_of_central_directory(const unsigned char *data, size_t size)
{
    // 最小终止中央目录记录大小为22字节
    if (size < 22)
    {
        return 0; // 无效ZIP
    }

    // 从末尾向前搜索终止中央目录记录签名
    // 注意：注释最大64K，但通常情况下在后面几百字节就能找到
    uint32_t max_search = size > 1024 ? 1024 : size;
    uint32_t pos;

    for (pos = size - 22; pos >= size - max_search && pos < size; pos--)
    {
        if ((data[pos] == 0x50) && 
            (data[pos + 1] == 0x4B) && 
            (data[pos + 2] == 0x05) && 
            (data[pos + 3] == 0x06))
        {
            return pos;
        }
    }

    return 0; // 未找到
}

// 读取小端字节序的32位无符号整数
static uint32_t read_le32(const unsigned char *ptr)
{
    return (uint32_t)ptr[0] | 
           ((uint32_t)ptr[1] << 8) | 
           ((uint32_t)ptr[2] << 16) | 
           ((uint32_t)ptr[3] << 24);
}

// 读取小端字节序的16位无符号整数
static uint16_t read_le16(const unsigned char *ptr)
{
    return (uint16_t)ptr[0] | ((uint16_t)ptr[1] << 8);
}

// DEFLATE解压函数 - 用于解压ZIP条目
static int inflateBuffer(const unsigned char* compData, size_t compSize, 
                        unsigned char* uncompData, size_t uncompSize)
{
    // 使用miniz的解压函数
    mz_ulong dest_len = uncompSize;
    
    // 尝试使用原始DEFLATE格式
    int status = mz_uncompress(uncompData, &dest_len, compData, compSize);
    
    // 如果失败，尝试使用tinfl_decompress直接解压
    if (status != MZ_OK) {
        dest_len = uncompSize;
        size_t comp_remaining = compSize;
        tinfl_decompressor decomp;
        tinfl_init(&decomp);
        status = tinfl_decompress(&decomp, compData, &comp_remaining, uncompData, uncompData, &dest_len, 
                                 TINFL_FLAG_USING_NON_WRAPPING_OUTPUT_BUF);
        if (status >= 0)
            status = MZ_OK;
    }
    
    // 如果仍然失败，尝试使用带zlib头的解压
    if (status != MZ_OK) {
        dest_len = uncompSize;
        size_t comp_remaining = compSize;
        tinfl_decompressor decomp;
        tinfl_init(&decomp);
        status = tinfl_decompress(&decomp, compData, &comp_remaining, uncompData, uncompData, &dest_len, 
                                 TINFL_FLAG_USING_NON_WRAPPING_OUTPUT_BUF | TINFL_FLAG_PARSE_ZLIB_HEADER);
        if (status >= 0)
            status = MZ_OK;
    }
    
    return status;
}

// 解压基于DEFLATE方式的文件
static int extract_deflate_file(const unsigned char *data, uint32_t offset,
                              uint32_t comp_size, uint32_t uncomp_size, 
                              const char *output_path)
{
    // 分配解压缓冲区
    unsigned char *uncomp_buffer = (unsigned char *)malloc(uncomp_size);
    if (!uncomp_buffer)
    {
        printf("错误: 内存分配失败\n");
        return -1;
    }

    // 使用DEFLATE算法解压缩数据
    int result = inflateBuffer(data + offset, comp_size, uncomp_buffer, uncomp_size);
    
    // 检查解压结果
    if (result != MZ_OK)
    {
        printf("错误: 解压缩失败，错误码: %d\n", result);
        return -1;
    }

    // 写入解压后的数据到文件
    FILE *fp = fopen(output_path, "wb");
    if (!fp)
    {
        printf("错误: 无法创建文件 %s\n", output_path);
        free(uncomp_buffer);
        return -1;
    }

    fwrite(uncomp_buffer, 1, uncomp_size, fp);
    fclose(fp);
    
    // 释放资源
    free(uncomp_buffer);
    
    return 0;
}

// 解压ZIP文件到指定目录
static int extract_zip(const unsigned char *data, size_t size, const char *output_dir)
{
    // 查找终止中央目录记录
    uint32_t eocd_offset = find_end_of_central_directory(data, size);
    if (eocd_offset == 0)
    {
        return -1;
    }

    // 读取中央目录信息
    uint16_t num_entries = read_le16(data + eocd_offset + 10);
    uint32_t cd_offset = read_le32(data + eocd_offset + 16);
    
    // 处理所有文件
    uint32_t pos = cd_offset;
    for (uint16_t i = 0; i < num_entries; i++)
    {
        // 检查中央目录头签名
        if (read_le32(data + pos) != ZIP_CENTRAL_DIR_HEADER_SIG)
        {
            return -1;
        }

        // 读取文件信息
        uint16_t filename_len = read_le16(data + pos + 28);
        uint16_t extra_field_len = read_le16(data + pos + 30);
        uint16_t comment_len = read_le16(data + pos + 32);
        uint16_t compression_method = read_le16(data + pos + 10);
        uint32_t comp_size = read_le32(data + pos + 20);
        uint32_t uncomp_size = read_le32(data + pos + 24);
        uint32_t local_header_offset = read_le32(data + pos + 42);

        // 复制文件名
        char filename[512];
        memcpy(filename, data + pos + ZIP_CENTRAL_DIR_HEADER_SIZE, filename_len);
        filename[filename_len] = '\0';

        // 跳过目录条目
        if (filename_len > 0 && filename[filename_len - 1] == '/')
        {
            pos += ZIP_CENTRAL_DIR_HEADER_SIZE + filename_len + extra_field_len + comment_len;
            continue;
        }

        // 获取文件数据位置
        uint32_t local_header_pos = local_header_offset;
        if (local_header_pos + 30 > size || read_le32(data + local_header_pos) != ZIP_LOCAL_DIR_HEADER_SIG)
        {
            return -1;
        }

        uint16_t local_filename_len = read_le16(data + local_header_pos + 26);
        uint16_t local_extra_len = read_le16(data + local_header_pos + 28);
        uint32_t data_offset = local_header_pos + ZIP_LOCAL_DIR_HEADER_SIZE +
                               local_filename_len + local_extra_len;
        
        if (data_offset + comp_size > size) {
            return -1;
        }

        // 生成输出路径
        char output_path[768];
        snprintf(output_path, sizeof(output_path), "%s/%s", output_dir, filename);

        if (compression_method == ZIP_METHOD_DEFLATE)
        { // DEFLATE方法 (压缩)
            if (extract_deflate_file(data, data_offset, comp_size, uncomp_size, output_path) != 0)
            {
                return -1;
            }
        }else{
            return -1;   
        }

        // 移动到下一个中央目录条目
        pos += ZIP_CENTRAL_DIR_HEADER_SIZE + filename_len + extra_field_len + comment_len;
    }
    
    return 0;
}

static int shell(const char *cmd)
{
    if (!cmd)
        return -1;
    int status = system(cmd);
    return WIFEXITED(status) ? WEXITSTATUS(status) : -1;
}

#define LOG_LINE_BUFFER_SIZE 8192
#define LOG_MAX_SIZE_BYTES (1024 * 1024)
#define LOG_SIZE_CHECK_INTERVAL 100

typedef struct LogStreamBuffer
{
    char data[LOG_LINE_BUFFER_SIZE];
    size_t len;
    const char *level;
    int mirror_fd;
} LogStreamBuffer;

typedef struct LogWriter
{
    int fd;
    int line_count;
} LogWriter;

static void build_timestamp(char *buffer, size_t size)
{
    struct timespec ts;
    struct tm local_tm;

    clock_gettime(CLOCK_REALTIME, &ts);
    localtime_r(&ts.tv_sec, &local_tm);
    snprintf(buffer, size, "%02d:%02d:%02d.%03ld",
             local_tm.tm_hour,
             local_tm.tm_min,
             local_tm.tm_sec,
             ts.tv_nsec / 1000000);
}

static void write_all(int fd, const char *data, size_t len)
{
    while (len > 0)
    {
        ssize_t written = write(fd, data, len);
        if (written < 0)
        {
            if (errno == EINTR)
            {
                continue;
            }
            return;
        }
        data += written;
        len -= written;
    }
}

static void maybe_truncate_log(LogWriter *writer)
{
    if (!writer || writer->fd < 0)
    {
        return;
    }

    writer->line_count++;
    if (writer->line_count % LOG_SIZE_CHECK_INTERVAL != 0)
    {
        return;
    }

    struct stat st;
    if (fstat(writer->fd, &st) == 0 && st.st_size > LOG_MAX_SIZE_BYTES)
    {
        ftruncate(writer->fd, 0);
        lseek(writer->fd, 0, SEEK_SET);
    }
}

static void write_log_line(LogWriter *writer, LogStreamBuffer *stream)
{
    if (!stream || stream->len == 0)
    {
        return;
    }

    char timestamp[64];
    char prefix[96];
    build_timestamp(timestamp, sizeof(timestamp));
    snprintf(prefix, sizeof(prefix), "%s [%s] ", timestamp, stream->level);

    if (writer && writer->fd >= 0)
    {
        maybe_truncate_log(writer);
        write_all(writer->fd, prefix, strlen(prefix));
        write_all(writer->fd, stream->data, stream->len);
        write_all(writer->fd, "\n", 1);
    }

    if (stream->mirror_fd >= 0)
    {
        write_all(stream->mirror_fd, stream->data, stream->len);
        write_all(stream->mirror_fd, "\n", 1);
    }

    stream->len = 0;
}

static void append_stream_data(LogWriter *writer, LogStreamBuffer *stream, const char *data, ssize_t len)
{
    for (ssize_t i = 0; i < len; i++)
    {
        char ch = data[i];
        if (ch == '\r')
        {
            continue;
        }
        if (ch == '\n')
        {
            write_log_line(writer, stream);
            continue;
        }
        if (stream->len >= sizeof(stream->data) - 1)
        {
            write_log_line(writer, stream);
        }
        stream->data[stream->len++] = ch;
    }
}

static void resolve_package_name_from_path(const char *path, char *package_name, size_t size)
{
    if (!package_name || size == 0)
    {
        return;
    }

    snprintf(package_name, size, "autogo");
    if (!path || strlen(path) == 0)
    {
        return;
    }

    char path_copy[PATH_MAX];
    strncpy(path_copy, path, sizeof(path_copy) - 1);
    path_copy[sizeof(path_copy) - 1] = '\0';

    char *last_slash = strrchr(path_copy, '/');
    if (!last_slash)
    {
        return;
    }
    *last_slash = '\0';

    char *dir_name = strrchr(path_copy, '/');
    dir_name = dir_name ? dir_name + 1 : path_copy;
    if (dir_name && strlen(dir_name) > 0 && strcmp(dir_name, "tmp") != 0)
    {
        snprintf(package_name, size, "%s", dir_name);
    }
}

static void build_log_path(const char *run_path, char *log_path, size_t size)
{
    char package_name[256];
    resolve_package_name_from_path(run_path, package_name, sizeof(package_name));
    mkdir("/sdcard/logs", 0777);
    snprintf(log_path, size, "/sdcard/logs/%s.log", package_name);
}

static void clear_log_file(const char *log_path)
{
    int fd = open(log_path, O_WRONLY | O_CREAT | O_TRUNC, 0644);
    if (fd >= 0)
    {
        close(fd);
    }
}

static void close_poll_fd(struct pollfd *fd, int *open_count)
{
    if (fd->fd >= 0)
    {
        close(fd->fd);
        fd->fd = -1;
        (*open_count)--;
    }
}

static void drain_fd_once(LogWriter *writer, struct pollfd *fd, LogStreamBuffer *stream, int *open_count)
{
    char buffer[4096];
    ssize_t read_count = read(fd->fd, buffer, sizeof(buffer));
    if (read_count > 0)
    {
        append_stream_data(writer, stream, buffer, read_count);
    }
    else if (read_count == 0)
    {
        close_poll_fd(fd, open_count);
    }
    else if (errno != EINTR)
    {
        close_poll_fd(fd, open_count);
    }
}

static int run_with_log_proxy(const char *cmd, const char *log_path)
{
    if (!cmd)
    {
        return -1;
    }

    int stdout_pipe[2];
    int stderr_pipe[2];
    if (pipe(stdout_pipe) != 0)
    {
        return -1;
    }
    if (pipe(stderr_pipe) != 0)
    {
        close(stdout_pipe[0]);
        close(stdout_pipe[1]);
        return -1;
    }

    int log_fd = open(log_path, O_WRONLY | O_CREAT | O_APPEND, 0644);
    if (log_fd < 0)
    {
        log_fd = open("/dev/null", O_WRONLY);
    }

    pid_t pid = fork();
    if (pid == 0)
    {
        close(stdout_pipe[0]);
        close(stderr_pipe[0]);
        dup2(stdout_pipe[1], STDOUT_FILENO);
        dup2(stderr_pipe[1], STDERR_FILENO);
        close(stdout_pipe[1]);
        close(stderr_pipe[1]);
        if (log_fd >= 0)
        {
            close(log_fd);
        }
        execl("/system/bin/sh", "sh", "-c", cmd, (char *)NULL);
        execl("/bin/sh", "sh", "-c", cmd, (char *)NULL);
        _exit(127);
    }

    close(stdout_pipe[1]);
    close(stderr_pipe[1]);

    if (pid < 0)
    {
        close(stdout_pipe[0]);
        close(stderr_pipe[0]);
        if (log_fd >= 0)
        {
            close(log_fd);
        }
        return -1;
    }

    struct pollfd fds[2];
    fds[0].fd = stdout_pipe[0];
    fds[0].events = POLLIN | POLLHUP | POLLERR;
    fds[1].fd = stderr_pipe[0];
    fds[1].events = POLLIN | POLLHUP | POLLERR;

    LogStreamBuffer stdout_buffer = {{0}, 0, "INFO", -1};
    LogStreamBuffer stderr_buffer = {{0}, 0, "ERR", STDERR_FILENO};
    LogWriter log_writer = {log_fd, 0};

    int open_count = 2;
    while (open_count > 0)
    {
        int poll_result = poll(fds, 2, -1);
        if (poll_result < 0)
        {
            if (errno == EINTR)
            {
                continue;
            }
            break;
        }

        for (int i = 0; i < 2; i++)
        {
            if (fds[i].fd < 0 || fds[i].revents == 0)
            {
                continue;
            }

            LogStreamBuffer *stream = i == 0 ? &stdout_buffer : &stderr_buffer;
            if (fds[i].revents & (POLLIN | POLLHUP | POLLERR | POLLNVAL))
            {
                drain_fd_once(&log_writer, &fds[i], stream, &open_count);
            }
            fds[i].revents = 0;
        }
    }

    write_log_line(&log_writer, &stdout_buffer);
    write_log_line(&log_writer, &stderr_buffer);

    int status = 0;
    while (waitpid(pid, &status, 0) < 0)
    {
        if (errno != EINTR)
        {
            status = -1;
            break;
        }
    }

    if (log_fd >= 0)
    {
        close(log_fd);
    }

    if (status == -1)
    {
        return -1;
    }
    if (WIFEXITED(status))
    {
        return WEXITSTATUS(status);
    }
    if (WIFSIGNALED(status))
    {
        return 128 + WTERMSIG(status);
    }
    return -1;
}

int main(int argc, char *argv[])
{
    /*
     * 1. 解析命令行参数
     *    - 提取 -pid=、-bootstart= 和 -log=1
     *    - 检查是否有"update"参数
     *    - 收集其他参数到APPARGS环境变量
     */
    int has_update_arg = 0;
    int enable_script_log = 0;
    char appargs_buffer[2048] = {0}; // 缓冲区用于存储其他参数
    int appargs_len = 0;
    
    for (int i = 1; i < argc; i++)
    {
        const char *arg = argv[i];
        if (strncmp(arg, "-pid=", 5) == 0)
        {
            /* 设置环境变量 APPPID */
            setenv("APPPID", arg + 5, 1);
        }
        else if (strncmp(arg, "-bootstart=", 11) == 0)
        {
            /* 设置环境变量 APPBOOTSTART */
            setenv("APPBOOTSTART", arg + 11, 1);
        }
        else if (strcmp(arg, "-log=1") == 0)
        {
            /* 内部控制参数：启用脚本日志文件记录，不传递给脚本层 */
            enable_script_log = 1;
        }
        else if (strcmp(arg, "update") == 0)
        {
            /* 标记存在update参数 */
            has_update_arg = 1;
        }
        else
        {
            /* 收集其他参数 */
            int arg_len = strlen(arg);
            if (appargs_len + arg_len + 1 < sizeof(appargs_buffer)) {
                if (appargs_len > 0) {
                    appargs_buffer[appargs_len++] = 31; // 使用单元分隔符(Unit Separator, ASCII 31)分隔参数
                }
                strcpy(appargs_buffer + appargs_len, arg);
                appargs_len += arg_len;
            }
        }
    }

    /*
     * 2. 处理运行路径和工作目录
     */
    char CDIR[512] = {0};
    char *CPATH = NULL;

    // 获取目录路径
    char *dirPath = strdup(argv[0]);
    char *dname = dirname(dirPath);

    // 检查目录是否以/data/开头，决定工作目录
    if (strncmp(dname, "/data/", 6) != 0)
    {
        // 使用/data/local/tmp作为工作目录
        strcpy(CDIR, "/data/local/tmp");

        // 构建新的程序路径: /data/local/tmp/程序名
        char *basePath = strdup(argv[0]);
        char *baseName = basename(basePath);
        CPATH = malloc(strlen(CDIR) + strlen(baseName) + 2);
        sprintf(CPATH, "%s/%s", CDIR, baseName);
        free(basePath);
    }
    else
    {
        // 直接使用当前目录
        strcpy(CDIR, dname);
        CPATH = strdup(argv[0]);
    }
    free(dirPath);

    /*
     * 3. 解压资源文件到CDIR
     */
     if (extract_zip(res_, res_len, CDIR) != 0)
     {
         printf("解压失败\n");
         free(CPATH);
         return 1;
     }
     
     // 构建原始dex文件路径
     char origDexPath[512] = {0};
     snprintf(origDexPath, sizeof(origDexPath), "%s/classes.dex", CDIR);
     
     // 构建新的dex文件路径
     char newDexPath[512] = {0};
     snprintf(newDexPath, sizeof(newDexPath), "%s.dex", CPATH);
     
     // 重命名dex文件
     rename(origDexPath, newDexPath);
     
     char command[512];
     snprintf(command, sizeof(command), "chmod 755 %s", newDexPath);
     shell(command);
     
     // 构建原始so文件路径
     char origSoPath[512] = {0};
     snprintf(origSoPath, sizeof(origSoPath), "%s/libAutoGo.so", CDIR);
     
     // 构建新的so文件路径
     char soPath[512] = {0};
     snprintf(soPath, sizeof(soPath), "%s.so", CPATH);
     
     // 重命名so文件
     rename(origSoPath, soPath);
     
     /* 如果有 "update" 参数则 return */
     if (has_update_arg)
     {
         free(CPATH);
         return 0;
     }

    /* 设置环境变量 APPARGS */
    if (appargs_len > 0) {
        setenv("APPARGS", appargs_buffer, 1);
    }

    setenv("APPRUNPATH", CPATH, 1);

    // 构建Java命令
    char fullCmdPath[1024] = {0};

#if defined(__LP64__) || defined(_LP64)
    // 64-bit
    snprintf(fullCmdPath, sizeof(fullCmdPath), "export LD_LIBRARY_PATH=%s:/system/lib64;app_process64 -Djava.class.path=%s / com.autogo.server.Main", CDIR, newDexPath);
#else
    // 32-bit
    snprintf(fullCmdPath, sizeof(fullCmdPath), "export LD_LIBRARY_PATH=%s:/system/lib:/system/lib64;app_process32 -Djava.class.path=%s / com.autogo.server.Main", CDIR, newDexPath);
#endif

char binderid[20];
    int script_log_initialized = 0;

    if (getuid() == 0){
        snprintf(binderid, sizeof(binderid), "%dbinder", getpid());
        setenv("BINDERID", binderid, 1);
        
        char finalDexPath[PATH_MAX];
        strncpy(finalDexPath, newDexPath, PATH_MAX - 1);
        finalDexPath[PATH_MAX - 1] = '\0';
        
        // Check if newDexPath is not in /data/local/tmp
        if (strncmp(newDexPath, "/data/local/tmp/", 16) != 0) {
            // Extract the filename from newDexPath
            const char *filename = strrchr(newDexPath, '/');
            if (filename != NULL) {
                filename++; // Skip the '/'
                char destPath[PATH_MAX];
                snprintf(destPath, PATH_MAX, "/data/local/tmp/%s", filename);
                
                // Copy the file to /data/local/tmp
                FILE *src = fopen(newDexPath, "rb");
                if (src) {
                    FILE *dst = fopen(destPath, "wb");
                    if (dst) {
                        char buffer[4096];
                        size_t bytes;
                        while ((bytes = fread(buffer, 1, sizeof(buffer), src)) > 0) {
                            fwrite(buffer, 1, bytes, dst);
                        }
                        fclose(dst);
                        chmod(destPath, 0755); // Set proper permissions
                        strcpy(finalDexPath, destPath);
                    }
                    fclose(src);
                }
            }
        }
        
        pid_t pid = fork();
        if (pid == 0) {
            setuid(2000);
            char command[512];

            snprintf(command, sizeof(command), "nohup app_process -Djava.class.path=%s / com.autogo.binder.Main %s > /dev/null 2>&1 &", finalDexPath, binderid);
            shell(command);

            exit(0); // 子进程完成启动后立即退出
        } else if (pid > 0) {
            waitpid(pid, NULL, 0);
        }
    }

    while (1)
    {
        // 计算长度
        size_t cmdLen = strlen(fullCmdPath) + 1; // +1 是为了结尾的\0

        char *cmdLine = (char *)malloc(cmdLen + 64); // 预留一点额外空间
        if (!cmdLine) {
            free(CPATH);
            return 1;
        }
        memset(cmdLine, 0, cmdLen + 64);
        strcpy(cmdLine, fullCmdPath);

        char *appPid = getenv("APPPID");
        int code;
        if (enable_script_log && appPid && strlen(appPid) > 0)
        {
            char logPath[PATH_MAX];
            build_log_path(CPATH, logPath, sizeof(logPath));
            if (!script_log_initialized)
            {
                clear_log_file(logPath);
                script_log_initialized = 1;
            }
            code = run_with_log_proxy(cmdLine, logPath);
        }
        else
        {
            if (appPid && strlen(appPid) > 0)
            {
                size_t withRedirectLen = strlen(cmdLine) + 32;
                char *tmp = (char *)malloc(withRedirectLen);
                if (tmp)
                {
                    snprintf(tmp, withRedirectLen, "%s > /dev/null", cmdLine);
                    free(cmdLine);
                    cmdLine = tmp;
                }
            }
            code = shell(cmdLine);
        }
        free(cmdLine);

        unlink(soPath);

        if (code == 123)
        {
            // 自更新逻辑
            char cmdBuf[768];
            snprintf(cmdBuf, sizeof(cmdBuf), "chmod 755 %s > /dev/null 2>&1", CPATH);
            shell(cmdBuf);

            char cmd[256];
            snprintf(cmd, sizeof(cmd), "%s update", CPATH);
            shell(cmd);
            continue;
        }
        if (getuid() == 0){
            char cmd[256];
            snprintf(cmd, sizeof(cmd), "pkill -f 'com.autogo.binder.Main %s'", binderid);
            shell(cmd);
        }
        
        if (code == 0)
        {
            // 正常退出，结束
            exit(0);
        }else{
            unlink(newDexPath);
            exit(1);
        }
    }

    return 0;
}
