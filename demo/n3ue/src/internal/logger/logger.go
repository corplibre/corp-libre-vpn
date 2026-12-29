// Modified by corp-libre from free5gc/n3iwue (c512b77).

package logger

import (
	"io"
	"time"

	formatter "github.com/antonfisher/nested-logrus-formatter"
	"github.com/sirupsen/logrus"
)

var log *logrus.Logger

var (
	AppLog     *logrus.Entry
	InitLog    *logrus.Entry
	CfgLog     *logrus.Entry
	IKELog     *logrus.Entry
	NASLog     *logrus.Entry
	ContextLog *logrus.Entry
	NWuCPLog   *logrus.Entry
)

func init() {
	log = logrus.New()
	log.SetReportCaller(false)

	log.Formatter = &formatter.Formatter{
		TimestampFormat: time.RFC3339,
		TrimMessages:    true,
		NoFieldsSpace:   true,
		HideKeys:        true,
		FieldsOrder:     []string{"component", "category"},
	}

	AppLog = log.WithFields(logrus.Fields{"component": "N3UE", "category": "APP"})
	InitLog = log.WithFields(logrus.Fields{"component": "N3UE", "category": "Init"})
	CfgLog = log.WithFields(logrus.Fields{"component": "N3UE", "category": "CFG"})
	ContextLog = log.WithFields(logrus.Fields{"component": "N3UE", "category": "Context"})
	IKELog = log.WithFields(logrus.Fields{"component": "N3UE", "category": "IKE"})
	NASLog = log.WithFields(logrus.Fields{"component": "N3UE", "category": "NAS"})
	NWuCPLog = log.WithFields(logrus.Fields{"component": "N3UE", "category": "NWuCP"})
}

// SetOutput redirects the log, for hosts where standard error goes nowhere.
func SetOutput(w io.Writer) {
	log.SetOutput(w)
}

func SetLogLevel(level logrus.Level) {
	log.SetLevel(level)
}

func SetReportCaller(enable bool) {
	log.SetReportCaller(enable)
}

// KeepRunning makes "fatal" log entries just log. Inside an app, exiting the process would take
// the user interface and every later attempt with it.
func KeepRunning() {
	log.ExitFunc = func(int) {}
}
