package main

import (
	"golang.org/x/time/rate"
	"init-container/internal/notifier"
	"k8s.io/utils/env"
	"time"
)

var (
	notifyRateLimiter *rate.Limiter
)

func init() {
	notifyRateLimiter = rate.NewLimiter(
		rate.Every(time.Second*1), // TODO: 改用配置参数
		1,
	)
}

func Notify() {
	if notifyRateLimiter.Allow() {
		NotifyImpl()
	}
}

func NotifyImmediately() {
	NotifyImpl()
}

func NotifyImpl() {
	notifier.GetNotifierManager().Notify(notifier.NewNotifierLogData(notifier.Context{
		JobId:         env.GetString("JOB_ID", "unknown"), // TODO
		PodName:       env.GetString("POD_NAME", "unknown"),
		OrgName:       env.GetString("AILAB_ORG_NAME", "unknown"),
		UserGroupName: env.GetString("AILAB_NAMESPACE", "unknown"),
	}))
}
