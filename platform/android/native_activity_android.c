#ifdef __ANDROID__

#include "native_activity_android.h"

#include <errno.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

static void writeCmd(RupaBridge* b, int8_t cmd) {
	if (!b || b->msgwrite < 0) {
		return;
	}
	ssize_t n;
	do {
		n = write(b->msgwrite, &cmd, sizeof(cmd));
	} while (n < 0 && errno == EINTR);
}

static void onStart(ANativeActivity* activity) {
	writeCmd((RupaBridge*)activity->instance, RUPA_CMD_START);
}

static void onResume(ANativeActivity* activity) {
	writeCmd((RupaBridge*)activity->instance, RUPA_CMD_RESUME);
}

static void onPause(ANativeActivity* activity) {
	writeCmd((RupaBridge*)activity->instance, RUPA_CMD_PAUSE);
}

static void onStop(ANativeActivity* activity) {
	writeCmd((RupaBridge*)activity->instance, RUPA_CMD_STOP);
}

static void onConfigurationChanged(ANativeActivity* activity) {
	writeCmd((RupaBridge*)activity->instance, RUPA_CMD_CONFIG_CHANGED);
}

static void onLowMemory(ANativeActivity* activity) {
	writeCmd((RupaBridge*)activity->instance, RUPA_CMD_LOW_MEMORY);
}

static void onNativeWindowResized(ANativeActivity* activity, ANativeWindow* window) {
	(void)window;
	writeCmd((RupaBridge*)activity->instance, RUPA_CMD_WINDOW_RESIZED);
}

static void onNativeWindowRedrawNeeded(ANativeActivity* activity, ANativeWindow* window) {
	(void)window;
	writeCmd((RupaBridge*)activity->instance, RUPA_CMD_WINDOW_REDRAW);
}

static void onNativeWindowCreated(ANativeActivity* activity, ANativeWindow* window) {
	RupaBridge* b = (RupaBridge*)activity->instance;
	if (!b) {
		return;
	}
	pthread_mutex_lock(&b->mu);
	b->pendingWindow = window;
	b->windowAck = 0;
	writeCmd(b, RUPA_CMD_INIT_WINDOW);
	while (!b->windowAck && !b->destroyed) {
		pthread_cond_wait(&b->cond, &b->mu);
	}
	pthread_mutex_unlock(&b->mu);
}

static void onNativeWindowDestroyed(ANativeActivity* activity, ANativeWindow* window) {
	(void)window;
	RupaBridge* b = (RupaBridge*)activity->instance;
	if (!b) {
		return;
	}
	pthread_mutex_lock(&b->mu);
	b->windowAck = 0;
	writeCmd(b, RUPA_CMD_TERM_WINDOW);
	while (!b->windowAck && !b->destroyed) {
		pthread_cond_wait(&b->cond, &b->mu);
	}
	pthread_mutex_unlock(&b->mu);
}

static void onInputQueueCreated(ANativeActivity* activity, AInputQueue* queue) {
	RupaBridge* b = (RupaBridge*)activity->instance;
	if (!b) {
		return;
	}
	pthread_mutex_lock(&b->mu);
	b->pendingInputQueue = queue;
	b->inputAck = 0;
	writeCmd(b, RUPA_CMD_INPUT_CHANGED);
	while (!b->inputAck && !b->destroyed) {
		pthread_cond_wait(&b->cond, &b->mu);
	}
	pthread_mutex_unlock(&b->mu);
}

static void onInputQueueDestroyed(ANativeActivity* activity, AInputQueue* queue) {
	(void)queue;
	RupaBridge* b = (RupaBridge*)activity->instance;
	if (!b) {
		return;
	}
	pthread_mutex_lock(&b->mu);
	b->pendingInputQueue = NULL;
	b->inputAck = 0;
	writeCmd(b, RUPA_CMD_INPUT_CHANGED);
	while (!b->inputAck && !b->destroyed) {
		pthread_cond_wait(&b->cond, &b->mu);
	}
	pthread_mutex_unlock(&b->mu);
}

static void onDestroy(ANativeActivity* activity) {
	RupaBridge* b = (RupaBridge*)activity->instance;
	if (!b) {
		return;
	}
	pthread_mutex_lock(&b->mu);
	b->destroyRequested = 1;
	writeCmd(b, RUPA_CMD_DESTROY);
	while (b->running && !b->destroyed) {
		pthread_cond_wait(&b->cond, &b->mu);
	}
	pthread_mutex_unlock(&b->mu);
	activity->instance = NULL;
	rupaBridgeFree(b);
}

RupaBridge* rupaBridgeCreate(ANativeActivity* activity) {
	RupaBridge* b = (RupaBridge*)calloc(1, sizeof(RupaBridge));
	if (!b) {
		return NULL;
	}
	b->activity = activity;
	b->config = AConfiguration_new();
	if (b->config && activity->assetManager) {
		AConfiguration_fromAssetManager(b->config, activity->assetManager);
	}
	pthread_mutex_init(&b->mu, NULL);
	pthread_cond_init(&b->cond, NULL);

	int msgpipe[2];
	if (pipe(msgpipe) != 0) {
		if (b->config) {
			AConfiguration_delete(b->config);
		}
		pthread_cond_destroy(&b->cond);
		pthread_mutex_destroy(&b->mu);
		free(b);
		return NULL;
	}
	b->msgread = msgpipe[0];
	b->msgwrite = msgpipe[1];

	activity->instance = b;
	activity->callbacks->onStart = onStart;
	activity->callbacks->onResume = onResume;
	activity->callbacks->onPause = onPause;
	activity->callbacks->onStop = onStop;
	activity->callbacks->onDestroy = onDestroy;
	activity->callbacks->onConfigurationChanged = onConfigurationChanged;
	activity->callbacks->onLowMemory = onLowMemory;
	activity->callbacks->onNativeWindowCreated = onNativeWindowCreated;
	activity->callbacks->onNativeWindowResized = onNativeWindowResized;
	activity->callbacks->onNativeWindowRedrawNeeded = onNativeWindowRedrawNeeded;
	activity->callbacks->onNativeWindowDestroyed = onNativeWindowDestroyed;
	activity->callbacks->onInputQueueCreated = onInputQueueCreated;
	activity->callbacks->onInputQueueDestroyed = onInputQueueDestroyed;
	return b;
}

void rupaBridgeFree(RupaBridge* b) {
	if (!b) {
		return;
	}
	if (b->msgread >= 0) {
		close(b->msgread);
		b->msgread = -1;
	}
	if (b->msgwrite >= 0) {
		close(b->msgwrite);
		b->msgwrite = -1;
	}
	if (b->config) {
		AConfiguration_delete(b->config);
		b->config = NULL;
	}
	pthread_cond_destroy(&b->cond);
	pthread_mutex_destroy(&b->mu);
	free(b);
}

void rupaBridgeMarkRunning(RupaBridge* b) {
	if (!b) {
		return;
	}
	pthread_mutex_lock(&b->mu);
	b->running = 1;
	pthread_cond_broadcast(&b->cond);
	pthread_mutex_unlock(&b->mu);
}

void rupaBridgeMarkDestroyed(RupaBridge* b) {
	if (!b) {
		return;
	}
	pthread_mutex_lock(&b->mu);
	b->destroyed = 1;
	b->running = 0;
	b->window = NULL;
	b->inputQueue = NULL;
	pthread_cond_broadcast(&b->cond);
	pthread_mutex_unlock(&b->mu);
}

int8_t rupaBridgeReadCmd(RupaBridge* b) {
	int8_t cmd = 0;
	if (!b || b->msgread < 0) {
		return 0;
	}
	if (read(b->msgread, &cmd, sizeof(cmd)) == sizeof(cmd)) {
		return cmd;
	}
	return 0;
}

ANativeWindow* rupaBridgeApplyInitWindow(RupaBridge* b) {
	if (!b) {
		return NULL;
	}
	pthread_mutex_lock(&b->mu);
	b->window = b->pendingWindow;
	b->windowAck = 1;
	pthread_cond_broadcast(&b->cond);
	ANativeWindow* win = b->window;
	pthread_mutex_unlock(&b->mu);
	return win;
}

void rupaBridgeAckTermWindow(RupaBridge* b) {
	if (!b) {
		return;
	}
	pthread_mutex_lock(&b->mu);
	b->window = NULL;
	b->pendingWindow = NULL;
	b->windowAck = 1;
	pthread_cond_broadcast(&b->cond);
	pthread_mutex_unlock(&b->mu);
}

void rupaBridgeApplyInputChanged(RupaBridge* b, ALooper* looper) {
	if (!b) {
		return;
	}
	pthread_mutex_lock(&b->mu);
	if (b->inputQueue != NULL) {
		AInputQueue_detachLooper(b->inputQueue);
	}
	b->inputQueue = b->pendingInputQueue;
	if (b->inputQueue != NULL && looper != NULL) {
		AInputQueue_attachLooper(b->inputQueue, looper, RUPA_LOOPER_ID_INPUT, NULL, NULL);
	}
	b->inputAck = 1;
	pthread_cond_broadcast(&b->cond);
	pthread_mutex_unlock(&b->mu);
}

void rupaBridgeDetachInput(RupaBridge* b) {
	if (!b) {
		return;
	}
	pthread_mutex_lock(&b->mu);
	if (b->inputQueue != NULL) {
		AInputQueue_detachLooper(b->inputQueue);
		b->inputQueue = NULL;
	}
	pthread_mutex_unlock(&b->mu);
}

int32_t rupaBridgeDensityDpi(RupaBridge* b) {
	if (!b || !b->config || !b->activity || !b->activity->assetManager) {
		return 160;
	}
	AConfiguration_fromAssetManager(b->config, b->activity->assetManager);
	int32_t dpi = AConfiguration_getDensity(b->config);
	if (dpi <= 0 || dpi == ACONFIGURATION_DENSITY_DEFAULT || dpi == ACONFIGURATION_DENSITY_NONE) {
		return 160;
	}
	return dpi;
}

void rupaBridgeShowSoftInput(RupaBridge* b, int show) {
	if (!b || !b->activity) {
		return;
	}
	if (show) {
		ANativeActivity_showSoftInput(b->activity, ANATIVEACTIVITY_SHOW_SOFT_INPUT_IMPLICIT);
	} else {
		ANativeActivity_hideSoftInput(b->activity, ANATIVEACTIVITY_HIDE_SOFT_INPUT_NOT_ALWAYS);
	}
}

void rupaLog(int prio, const char* msg) {
	__android_log_write(prio, "rupa", msg ? msg : "");
}

#endif // __ANDROID__
