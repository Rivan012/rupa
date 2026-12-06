#ifndef RUPA_NATIVE_ACTIVITY_ANDROID_H
#define RUPA_NATIVE_ACTIVITY_ANDROID_H

#ifdef __ANDROID__

#include <android/configuration.h>
#include <android/input.h>
#include <android/log.h>
#include <android/looper.h>
#include <android/native_activity.h>
#include <android/native_window.h>
#include <pthread.h>
#include <stdint.h>

enum {
	RUPA_LOOPER_ID_CMD = 1,
	RUPA_LOOPER_ID_INPUT = 2,
};

enum {
	RUPA_CMD_INPUT_CHANGED = 1,
	RUPA_CMD_INIT_WINDOW = 2,
	RUPA_CMD_TERM_WINDOW = 3,
	RUPA_CMD_WINDOW_RESIZED = 4,
	RUPA_CMD_WINDOW_REDRAW = 5,
	RUPA_CMD_CONFIG_CHANGED = 6,
	RUPA_CMD_LOW_MEMORY = 7,
	RUPA_CMD_START = 8,
	RUPA_CMD_RESUME = 9,
	RUPA_CMD_PAUSE = 10,
	RUPA_CMD_STOP = 11,
	RUPA_CMD_DESTROY = 12,
};

typedef struct RupaBridge {
	ANativeActivity* activity;
	AConfiguration* config;
	int msgread;
	int msgwrite;
	pthread_mutex_t mu;
	pthread_cond_t cond;
	ANativeWindow* window;
	ANativeWindow* pendingWindow;
	AInputQueue* inputQueue;
	AInputQueue* pendingInputQueue;
	int windowAck;
	int inputAck;
	int destroyRequested;
	int destroyed;
	int running;
} RupaBridge;

RupaBridge* rupaBridgeCreate(ANativeActivity* activity);
void rupaBridgeFree(RupaBridge* b);
void rupaBridgeMarkRunning(RupaBridge* b);
void rupaBridgeMarkDestroyed(RupaBridge* b);
int8_t rupaBridgeReadCmd(RupaBridge* b);
ANativeWindow* rupaBridgeApplyInitWindow(RupaBridge* b);
void rupaBridgeAckTermWindow(RupaBridge* b);
void rupaBridgeApplyInputChanged(RupaBridge* b, ALooper* looper);
void rupaBridgeDetachInput(RupaBridge* b);
int32_t rupaBridgeDensityDpi(RupaBridge* b);
void rupaBridgeShowSoftInput(RupaBridge* b, int show);
void rupaLog(int prio, const char* msg);

#endif // __ANDROID__
#endif // RUPA_NATIVE_ACTIVITY_ANDROID_H
