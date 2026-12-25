#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/stat.h>
#include <time.h>

#include <libubox/blobmsg.h>
#include <libubox/uloop.h>
#include <libubox/utils.h>
#include <libubus.h>

#define STATUS_PATH "/var/run/volte-gateway/status.json"
#define STATUS_MAX 65536
#define STATUS_STALE_SECONDS 30

static struct ubus_context *ubus_ctx;
static struct blob_buf reply_buf;

static void send_reply(struct ubus_context *ctx, struct ubus_request_data *request)
{
	ubus_send_reply(ctx, request, reply_buf.head);
	blob_buf_free(&reply_buf);
}

static int read_status(char *buffer, size_t capacity)
{
	FILE *file;
	struct stat status_stat;
	size_t length;

	file = fopen(STATUS_PATH, "r");
	if (!file)
		return -errno;
	if (fstat(fileno(file), &status_stat) != 0) {
		int error = errno;
		fclose(file);
		return -error;
	}
	if (difftime(time(NULL), status_stat.st_mtime) > STATUS_STALE_SECONDS) {
		fclose(file);
		return -ESTALE;
	}

	length = fread(buffer, 1, capacity - 1, file);
	if (ferror(file)) {
		int error = errno ? errno : EIO;
		fclose(file);
		return -error;
	}
	if (!feof(file)) {
		fclose(file);
		return -EFBIG;
	}
	fclose(file);
	if (length == 0)
		return -ENODATA;
	buffer[length] = '\0';
	return 0;
}

static int status_handler(struct ubus_context *ctx, struct ubus_object *obj,
			  struct ubus_request_data *request, const char *method,
			  struct blob_attr *message)
{
	char *json;
	int result;

	(void)obj;
	(void)method;
	(void)message;

	json = calloc(1, STATUS_MAX + 1);
	if (!json) {
		blob_buf_init(&reply_buf, 0);
		blobmsg_add_u8(&reply_buf, "available", 0);
		blobmsg_add_string(&reply_buf, "error", "out of memory");
			send_reply(ctx, request);
		return 0;
	}

	result = read_status(json, STATUS_MAX + 1);
	blob_buf_init(&reply_buf, 0);
	if (result < 0) {
		blobmsg_add_u8(&reply_buf, "available", 0);
		blobmsg_add_string(&reply_buf, "error",
				   result == -ENOENT ? "status snapshot not ready" :
				   result == -EFBIG ? "status snapshot exceeds size limit" :
				   result == -ESTALE ? "status snapshot is stale" :
				   "cannot read status snapshot");
	} else {
		blobmsg_add_string(&reply_buf, "snapshot", json);
	}
	free(json);
	send_reply(ctx, request);
	return 0;
}

static const struct ubus_method methods[] = {
	UBUS_METHOD_NOARG("status", status_handler),
};

static struct ubus_object_type object_type =
	UBUS_OBJECT_TYPE("volte_gateway", methods);

static struct ubus_object object = {
	.name = "volte-gateway",
	.type = &object_type,
	.methods = methods,
	.n_methods = ARRAY_SIZE(methods),
};

int main(void)
{
	int result;

	if (uloop_init() != 0) {
		fprintf(stderr, "volte-gateway-ubus: uloop_init failed\n");
		return EXIT_FAILURE;
	}

	ubus_ctx = ubus_connect(NULL);
	if (!ubus_ctx) {
		fprintf(stderr, "volte-gateway-ubus: cannot connect to ubus\n");
		uloop_done();
		return EXIT_FAILURE;
	}

	ubus_add_uloop(ubus_ctx);
	result = ubus_add_object(ubus_ctx, &object);
	if (result != 0) {
		fprintf(stderr, "volte-gateway-ubus: cannot register object: %s\n",
			ubus_strerror(result));
		ubus_free(ubus_ctx);
		uloop_done();
		return EXIT_FAILURE;
	}

	uloop_run();
	ubus_free(ubus_ctx);
	uloop_done();
	return EXIT_SUCCESS;
}
