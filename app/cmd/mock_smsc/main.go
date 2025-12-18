package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fiorix/go-smpp/smpp/pdu"
	"github.com/fiorix/go-smpp/smpp/pdu/pdufield"
	"github.com/fiorix/go-smpp/smpp/smpptest"
)

func main() {
	server := smpptest.NewServer()
	server.User = "user"
	server.Passwd = "pass"
	
	server.Handler = helperHandler(func(c smpptest.Conn, m pdu.Body) {
		handlePDU(c, m)
	})

	fmt.Printf("Mock SMSC started at %s\n", server.Addr())
	fmt.Printf("Credentials: User=%s Pass=%s\n", server.User, server.Passwd)
	fmt.Println("Please update SMPP_PORT in .env if needed (copy the port from above)")

	// Keep running
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	<-sigs
	fmt.Println("Shutting down Mock SMSC...")
}

func handlePDU(c smpptest.Conn, m pdu.Body) {
	switch m.Header().ID {
	case pdu.SubmitSMID:
		handleSubmitSM(c, m)
	case pdu.EnquireLinkID:
		handleEnquireLink(c, m)
	case pdu.UnbindID:
		handleUnbind(c, m)
	}
}

func handleSubmitSM(c smpptest.Conn, m pdu.Body) {
	// Extract fields
	src := m.Fields()[pdufield.SourceAddr]
	dst := m.Fields()[pdufield.DestinationAddr]
	text := m.Fields()[pdufield.ShortMessage]
	
	srcStr := ""
	if src != nil {
		srcStr = src.String()
	}
	dstStr := ""
	if dst != nil {
		dstStr = dst.String()
	}
	
	fmt.Printf("Received SMS: From=%s To=%s Text=%q\n", srcStr, dstStr, text)

	// Generate Message ID
	msgID := fmt.Sprintf("%d", rand.Int63())

	// Send SubmitSMResp
	resp := pdu.NewSubmitSMResp()
	resp.Header().Seq = m.Header().Seq
	resp.Fields().Set(pdufield.MessageID, msgID)
	
	if err := c.Write(resp); err != nil {
		log.Printf("Failed to write SubmitSMResp: %v", err)
		return
	}
	
	fmt.Printf("Sent SubmitSMResp: MsgID=%s\n", msgID)

	// Simulate DLR
	// Check if registered_delivery is set
	regDel := m.Fields()[pdufield.RegisteredDelivery]
	if regDel != nil {
		val := regDel.Bytes()[0]
		if val > 0 {
			go sendDLR(c, srcStr, dstStr, msgID, text.String())
		}
	}
}

func sendDLR(c smpptest.Conn, src, dst, msgID, text string) {
	// Wait 2 seconds
	time.Sleep(2 * time.Second)

	// Format DLR text (standard format)
	// id:IIIIIIIIII sub:001 dlvrd:001 submit date:YYMMDDhhmm done date:YYMMDDhhmm stat:DELIVRD err:000 text:xxxx
	ts := time.Now().Format("0601021504")
	dlrText := fmt.Sprintf("id:%s sub:001 dlvrd:001 submit date:%s done date:%s stat:DELIVRD err:000 text:%.20s", 
		msgID, ts, ts, text)

	// Create DeliverSM
	dlr := pdu.NewDeliverSM()
	
	dlr.Fields().Set(pdufield.SourceAddr, dst)
	dlr.Fields().Set(pdufield.DestinationAddr, src)
	dlr.Fields().Set(pdufield.ESMClass, 0x04) // DLR
	dlr.Fields().Set(pdufield.ShortMessage, dlrText)
	
	if err := c.Write(dlr); err != nil {
		log.Printf("Failed to write DLR: %v", err)
		return
	}
	
	fmt.Printf("Sent DLR for MsgID=%s\n", msgID)
}

func handleEnquireLink(c smpptest.Conn, m pdu.Body) {
	resp := pdu.NewEnquireLinkResp()
	resp.Header().Seq = m.Header().Seq
	c.Write(resp)
}

func handleUnbind(c smpptest.Conn, m pdu.Body) {
	resp := pdu.NewUnbindResp()
	resp.Header().Seq = m.Header().Seq
	c.Write(resp)
}

// Helper to adapt function signature
func helperHandler(f func(smpptest.Conn, pdu.Body)) func(smpptest.Conn, pdu.Body) {
	return f
}
