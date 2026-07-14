package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/lixuanqun/go-mrcp/engine"
	"github.com/lixuanqun/go-mrcp/internal/signaling"
	"github.com/lixuanqun/go-mrcp/server"
)

func main() {
	sipAddr := flag.String("sip", "0.0.0.0:8060", "SIP listen address")
	mrcpAddr := flag.String("mrcp", "0.0.0.0:1544", "MRCPv2 TCP listen address")
	host := flag.String("host", "127.0.0.1", "Public IP advertised in SDP")
	rtpMin := flag.Int("rtp-min", 40000, "RTP port pool min")
	rtpMax := flag.Int("rtp-max", 40100, "RTP port pool max")
	asrText := flag.String("asr-text", "yes", "Mock ASR result text")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	mrcpSrv := server.New(server.Config{
		SIPHost:  *host,
		SIPAddr:  *sipAddr,
		MRCPAddr: *mrcpAddr,
		RTPHost:  *host,
		RTPMin:   *rtpMin,
		RTPMax:   *rtpMax,
		Factory:  &engine.MockFactory{ASRText: *asrText},
		Log:      log,
	})

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		log.Info("MRCPv2 TCP listening", "addr", *mrcpAddr)
		if err := mrcpSrv.StartMRCP(ctx); err != nil {
			log.Error("mrcp server stopped", "err", err)
			cancel()
		}
	}()
	signaling.WaitReady()

	ua, err := signaling.NewUA(signaling.UAConfig{
		ListenAddr: *sipAddr,
		PublicHost: *host,
		Log:        log,
		MRCP:       mrcpSrv,
	})
	if err != nil {
		log.Error("sip ua", "err", err)
		os.Exit(1)
	}
	defer ua.Close()

	log.Info("SIP listening", "addr", *sipAddr, "host", *host)
	if err := ua.ListenAndServe(ctx); err != nil && ctx.Err() == nil {
		log.Error("sip server", "err", err)
		os.Exit(1)
	}
}
