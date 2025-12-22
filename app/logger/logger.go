package logger

import "go.uber.org/zap"

var Log *zap.Logger // exported & accessible everywhere

// Init initializes the Zap logger
func Init() error {
    l, err := zap.NewProduction()
    if err != nil {
        return err
    }
    Log = l
    return nil
}
