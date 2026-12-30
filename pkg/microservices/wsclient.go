package microservices

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"

	ws "github.com/gorilla/websocket"
)

type edgeletAPIWsClient struct {
	options ClientOptions
	hosts   *hostSelector
}

func newEdgeletAPIWsClient(options ClientOptions, hosts *hostSelector) *edgeletAPIWsClient {
	return &edgeletAPIWsClient{options: options, hosts: hosts}
}

func (client *edgeletAPIWsClient) connectToControlWs(signalChannel chan<- byte) {
	attempt := 0
	for {
		conn, err := client.dialControlWS()
		if err != nil {
			attempt++
			logger.Println(err.Error(), "Reconnecting to EdgeletAPI control ws...")
			sleepWithCap(attempt, client.options.WSReconnectBaseDelay, client.options.WSReconnectMaxDelay)
			continue
		}
		logger.Println("Control ws connection has been established.")
		attempt = 0
		// listenControl returns only on a read or write error, never nil.
		err = client.listenControl(conn, signalChannel)
		logger.Println("Control ws reconnect after corruption:", err.Error())
		_ = conn.Close()
	}
}

func (client *edgeletAPIWsClient) dialControlWS() (*ws.Conn, error) {
	dialer := ws.Dialer{
		HandshakeTimeout: client.options.WSHandshakeTimeout,
	}
	if client.options.UseTLS {
		rootCAs, err := loadRootCAs(client.options.CAPath)
		if err != nil {
			return nil, err
		}
		dialer.TLSClientConfig = buildTLSConfig(rootCAs)
	}

	if _, err := readBearerToken(client.options.TokenPath); err != nil {
		return nil, err
	}

	var conn *ws.Conn
	err := client.hosts.try(URLGetControlWSV1, func(host string) (bool, error) {
		token, err := readBearerToken(client.options.TokenPath)
		if err != nil {
			return false, err
		}
		header := http.Header{}
		header.Set("Authorization", "Bearer "+token)

		url := fmt.Sprint(client.options.wsBaseURLForHost(host), URLGetControlWSV1)
		dialed, _, err := dialer.Dial(url, header)
		if err != nil {
			return false, err
		}
		conn = dialed
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	setCustomPingHandler(conn)
	return conn, nil
}

func (client *edgeletAPIWsClient) listenControl(conn *ws.Conn, signalChannel chan<- byte) error {
	for {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		if len(payload) == 0 {
			continue
		}
		if payload[0] != CodeControlSignal {
			continue
		}
		signalChannel <- payload[0]
		if err := conn.WriteMessage(ws.BinaryMessage, []byte{CodeAck}); err != nil {
			return err
		}
	}
}

func buildTLSConfig(rootCAs *x509.CertPool) *tls.Config {
	return &tls.Config{
		RootCAs:    rootCAs,
		MinVersion: tls.VersionTLS12,
	}
}
