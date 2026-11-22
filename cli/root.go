package cli

import (
	"blblcd/client"
	"blblcd/model"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	Inject      *model.Injection
	cookieFile  string
	output      string
	mapping     bool
	workers     int
	corder      int
	imgDownload bool
	maxTryCount int
	maxDelaySec float64
	csvEncoding string
)

var rootCmd = &cobra.Command{
	Use:   "blblcd",
	Short: "a command line tool for downloading bilibili comment",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("please type `blblcd -help` for more information")
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&cookieFile, "cookie", "c", "./cookie.text", "cookie文件路径")
	rootCmd.PersistentFlags().StringVarP(&output, "output", "o", "./output", "保存目录")
	rootCmd.PersistentFlags().BoolVarP(&mapping, "mapping", "m", false, "是否统计输出地图")
	rootCmd.PersistentFlags().BoolVarP(&imgDownload, "img-download", "i", false, "是否下载评论中的图片")
	rootCmd.PersistentFlags().IntVarP(&workers, "workers", "w", 5, "最大并发数（视频并发数，也是单视频内请求并发数）")
	rootCmd.PersistentFlags().IntVarP(&maxTryCount, "max-try-count", "u", 3, "当爬取结果为空时请求最大尝试次数")
	rootCmd.PersistentFlags().Float64VarP(&maxDelaySec, "max-delay", "d", 1, "每次请求前随机延迟的最大秒数，0 表示不延迟")
	rootCmd.PersistentFlags().IntVarP(&corder, "corder", "v", 2, "爬取时评论排序方式，0：按热度，1：按热度+按时间，2：按时间，3：按热度")
	rootCmd.PersistentFlags().StringVar(&csvEncoding, "csv-encoding", "utf8", "CSV 文件编码：utf8（默认，带 BOM，Excel 可直接打开）或 gbk（可能丢失 emoji/生僻字）")

	rootCmd.PersistentPreRun = func(cmd *cobra.Command, args []string) {
		client.SetMaxConcurrency(workers)
	}
}

func Execute(injection *model.Injection) {
	Inject = injection
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
