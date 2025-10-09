package logger

import (
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var Logger *zap.Logger

var once = sync.Once{}

func init() {
	once.Do(func() {
		// TODO: add production/development config variable
		config := zap.NewProductionEncoderConfig()
		config.EncodeTime = zapcore.ISO8601TimeEncoder // replaces timestamp encoding
		jsonEncoder := zapcore.NewJSONEncoder(config)

		// TODO: add logging configuration to config
		fileWriter := zapcore.AddSync(&lumberjack.Logger{
			Filename:   "./logs/json.log",
			MaxBackups: 5,
			MaxAge:     30,   //days
			MaxSize:    10,   // megabytes
			Compress:   true, // disabled by default
			LocalTime:  false,
		})

		stdOutWriter := zapcore.AddSync(os.Stdout)
		defaultLogLevel := zapcore.InfoLevel
		core := zapcore.NewTee(
			zapcore.NewCore(jsonEncoder, fileWriter, defaultLogLevel),
			zapcore.NewCore(jsonEncoder, stdOutWriter, defaultLogLevel),
		)

		Logger = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	})
}
