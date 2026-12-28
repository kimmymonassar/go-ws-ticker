package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestTradeIsDecoded(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	parseJsonData([]byte(`{"e":"aggTrade","E":123456789,"s":"BTCUSDT","a":5933014,"p":"50000.10","q":"0.5","f":100,"l":105,"T":123456785,"m":true,"M":false}`))
	os.Stdout = stdout
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}

	want := "{EventType:aggTrade EventTime:123456789 Symbol:BTCUSDT AggregateTradeId:5933014 Price:50000.10 Quantity:0.5 FirstTradeId:100 LastTradeId:105 TradeTime:123456785 IsBuyerMarketMaker:true Ignore:false}"
	if got := strings.TrimSpace(string(out)); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
