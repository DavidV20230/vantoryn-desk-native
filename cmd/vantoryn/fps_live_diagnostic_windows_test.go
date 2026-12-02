package main
import("context"; "testing"; "time"; "os"; "strconv")
func TestBundledFPSLiveDiagnostic(t *testing.T) {
 id, _ := strconv.Atoi(os.Getenv("VANTORYN_FPS_DIAG_PID"))
 if id == 0 { t.Skip("live game PID required") }
 t.Logf("service running: %v", pmRunServiceExists())
 ctx,cancel:=context.WithTimeout(context.Background(),8*time.Second);defer cancel()
 events:=make(chan pmServiceResult,32)
 err:=make(chan error,1)
 go func(){err<-pmonFPSWorker(ctx,uint32(id),events)}()
 for { select {
 case e:=<-err: t.Fatalf("PID %d service capture: %v",id,e)
 case v:=<-events: t.Logf("PID %d service event: %+v",id,v)
 if v.data.Active { return }
 } }
}

