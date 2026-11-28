package udx

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

func TestUDXPacketEncodingAndDecoding(t *testing.T) {
	packet := &Packet{
		Flags:    FlagDATA | FlagACK,
		StreamID: 0x01020304,
		Window:   0x05060708,
		Seq:      101,
		Ack:      55,
		Payload:  []byte("Holepunch UDX Canonical Datagram"),
	}

	encoded, err := packet.Encode()
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	if len(encoded) != HeaderSize+len(packet.Payload) {
		t.Fatalf("expected packet len %d, got %d", HeaderSize+len(packet.Payload), len(encoded))
	}

	// Byte 0: Magic (0xFF)
	if encoded[0] != MagicByte {
		t.Errorf("expected magic 0xFF, got 0x%02x", encoded[0])
	}
	// Byte 1: Version (0x01)
	if encoded[1] != Version {
		t.Errorf("expected version 1, got %d", encoded[1])
	}
	// Byte 2: Flags
	if encoded[2] != packet.Flags {
		t.Errorf("expected flags 0x%02x, got 0x%02x", packet.Flags, encoded[2])
	}
	// Byte 3: DataOffset (0)
	if encoded[3] != 0 {
		t.Errorf("expected data offset 0, got %d", encoded[3])
	}
	// Bytes 4-7: StreamID (Little-Endian)
	streamIDLE := binary.LittleEndian.Uint32(encoded[4:8])
	if streamIDLE != packet.StreamID {
		t.Errorf("expected Little-Endian StreamID 0x%x, got 0x%x", packet.StreamID, streamIDLE)
	}
	// Bytes 8-11: Window (Little-Endian)
	winLE := binary.LittleEndian.Uint32(encoded[8:12])
	if winLE != packet.Window {
		t.Errorf("expected Little-Endian Window 0x%x, got 0x%x", packet.Window, winLE)
	}
	// Bytes 12-15: Seq (Little-Endian)
	seqLE := binary.LittleEndian.Uint32(encoded[12:16])
	if seqLE != packet.Seq {
		t.Errorf("expected Little-Endian Seq %d, got %d", packet.Seq, seqLE)
	}
	// Bytes 16-19: Ack (Little-Endian)
	ackLE := binary.LittleEndian.Uint32(encoded[16:20])
	if ackLE != packet.Ack {
		t.Errorf("expected Little-Endian Ack %d, got %d", packet.Ack, ackLE)
	}

	decoded, err := DecodePacket(encoded)
	if err != nil {
		t.Fatalf("DecodePacket failed: %v", err)
	}

	if decoded.Flags != packet.Flags {
		t.Errorf("Flags mismatch: %d vs %d", decoded.Flags, packet.Flags)
	}
	if decoded.StreamID != packet.StreamID {
		t.Errorf("StreamID mismatch: %d vs %d", decoded.StreamID, packet.StreamID)
	}
	if decoded.Window != packet.Window {
		t.Errorf("Window mismatch: %d vs %d", decoded.Window, packet.Window)
	}
	if decoded.Seq != packet.Seq {
		t.Errorf("Seq mismatch: %d vs %d", decoded.Seq, packet.Seq)
	}
	if decoded.Ack != packet.Ack {
		t.Errorf("Ack mismatch: %d vs %d", decoded.Ack, packet.Ack)
	}
	if !bytes.Equal(decoded.Payload, packet.Payload) {
		t.Errorf("Payload mismatch: %s vs %s", decoded.Payload, packet.Payload)
	}
}

func TestUDXSocketLoopbackStreamTransfer(t *testing.T) {
	// Server socket
	serverSock, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("Server Listen failed: %v", err)
	}
	defer serverSock.Close()

	// Client socket
	clientSock, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("Client Listen failed: %v", err)
	}
	defer clientSock.Close()

	serverAddr := serverSock.Addr().(*net.UDPAddr)

	msgFromClient := []byte("Hello from UDX Client via reliable multiplexed UDP!")
	msgFromServer := []byte("ACK reply from UDX Server over virtual Stream!")

	var wg sync.WaitGroup
	wg.Add(2)

	// Server goroutine
	go func() {
		defer wg.Done()
		stream, err := serverSock.Accept()
		if err != nil {
			t.Errorf("Server Accept failed: %v", err)
			return
		}
		defer stream.Close()

		buf := make([]byte, len(msgFromClient))
		_, err = io.ReadFull(stream, buf)
		if err != nil {
			t.Errorf("Server ReadFull failed: %v", err)
			return
		}
		if !bytes.Equal(buf, msgFromClient) {
			t.Errorf("Server received mismatch: %s vs %s", buf, msgFromClient)
		}

		// Reply
		_, err = stream.Write(msgFromServer)
		if err != nil {
			t.Errorf("Server Write failed: %v", err)
		}
	}()

	// Client goroutine
	go func() {
		defer wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		stream, err := clientSock.Dial(ctx, serverAddr)
		if err != nil {
			t.Errorf("Client Dial failed: %v", err)
			return
		}
		defer stream.Close()

		// Write message
		_, err = stream.Write(msgFromClient)
		if err != nil {
			t.Errorf("Client Write failed: %v", err)
			return
		}

		// Read reply
		buf := make([]byte, len(msgFromServer))
		_, err = io.ReadFull(stream, buf)
		if err != nil {
			t.Errorf("Client ReadFull failed: %v", err)
			return
		}
		if !bytes.Equal(buf, msgFromServer) {
			t.Errorf("Client received mismatch: %s vs %s", buf, msgFromServer)
		}
	}()

	wg.Wait()
}

func TestUDXLargeDataStreaming(t *testing.T) {
	serverSock, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("Server Listen failed: %v", err)
	}
	defer serverSock.Close()

	clientSock, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("Client Listen failed: %v", err)
	}
	defer clientSock.Close()

	serverAddr := serverSock.Addr().(*net.UDPAddr)

	// 64 KB of payload (spanning multiple MTU packets)
	largeData := make([]byte, 64*1024)
	for i := range largeData {
		largeData[i] = byte(i % 256)
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		stream, err := serverSock.Accept()
		if err != nil {
			t.Errorf("Server Accept failed: %v", err)
			return
		}
		defer stream.Close()

		received := make([]byte, len(largeData))
		_, err = io.ReadFull(stream, received)
		if err != nil {
			t.Errorf("Server ReadFull large failed: %v", err)
			return
		}

		if !bytes.Equal(received, largeData) {
			t.Errorf("Large data payload corrupted during streaming")
		}
	}()

	go func() {
		defer wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		stream, err := clientSock.Dial(ctx, serverAddr)
		if err != nil {
			t.Errorf("Client Dial failed: %v", err)
			return
		}
		defer stream.Close()

		_, err = stream.Write(largeData)
		if err != nil {
			t.Errorf("Client Write large failed: %v", err)
		}
	}()

	wg.Wait()
}

func TestUDXHolepunchBurst(t *testing.T) {
	serverSock, _ := Listen("127.0.0.1:0")
	defer serverSock.Close()

	clientSock, _ := Listen("127.0.0.1:0")
	defer clientSock.Close()

	serverAddr := serverSock.Addr().(*net.UDPAddr)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		stream, err := serverSock.Accept()
		if err != nil {
			return
		}
		defer stream.Close()
		_, _ = stream.Write([]byte("Punched!"))
	}()

	go func() {
		defer wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		stream, err := Holepunch(ctx, clientSock, serverAddr, PunchOptions{
			Bursts:   3,
			Interval: 10 * time.Millisecond,
		})
		if err != nil {
			t.Errorf("Holepunch dial failed: %v", err)
			return
		}
		defer stream.Close()

		buf := make([]byte, 8)
		_, _ = io.ReadFull(stream, buf)
		if string(buf) != "Punched!" {
			t.Errorf("unexpected punch response: %s", string(buf))
		}
	}()

	wg.Wait()
}

func TestUDXOutOfOrderPacketReassembly(t *testing.T) {
	sock, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer sock.Close()

	dummyAddr, _ := net.ResolveUDPAddr("udp", "127.0.0.1:9999")
	stream := newStream(sock, 10, 20, dummyAddr, false)
	defer stream.Close()

	// Feed packets out-of-order: Seq 3, Seq 2, Seq 1
	p3 := &Packet{Flags: FlagDATA, StreamID: 10, Seq: 3, Payload: []byte("world!")}
	p2 := &Packet{Flags: FlagDATA, StreamID: 10, Seq: 2, Payload: []byte(" brave ")}
	p1 := &Packet{Flags: FlagDATA, StreamID: 10, Seq: 1, Payload: []byte("Hello")}

	stream.onPacket(p3)
	stream.onPacket(p2)
	stream.onPacket(p1)

	buf := make([]byte, 18)
	n, err := io.ReadFull(stream, buf)
	if err != nil {
		t.Fatalf("ReadFull failed: %v", err)
	}
	expected := "Hello brave world!"
	if string(buf[:n]) != expected {
		t.Fatalf("expected %q, got %q", expected, string(buf[:n]))
	}
}
