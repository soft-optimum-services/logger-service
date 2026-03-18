package main

import (
	"context"
	"log"
	"log-service/data"
	"time"
)

// RPCServer is the type for our RPC Server. Methods that take this as a receiver are available
// over RPC, as long as they are exported.
type RPCServer struct{}

// RPCPayload is the type for data we receive from RPC
type RPCPayload struct {
	Name string
	Data string
}

func (r *RPCServer) logToCollection(collectionName string, payload RPCPayload, resp *string) error {
	collection := client.Database(databaseName).Collection(collectionName)
	now := time.Now()
	_, err := collection.InsertOne(context.TODO(), data.LogEntry{
		Name:      payload.Name,
		Data:      payload.Data,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		log.Println("error writing to mongo", err)
		return err
	}
	*resp = "Processed payload via RPC:" + payload.Name
	return nil
}

// LogInfo writes payload to the info collection
func (r *RPCServer) LogInfo(payload RPCPayload, resp *string) error {
	return r.logToCollection("info", payload, resp)
}

// LogWarning writes payload to the warning collection
func (r *RPCServer) LogWarning(payload RPCPayload, resp *string) error {
	return r.logToCollection("warning", payload, resp)
}

// LogError writes payload to the error collection
func (r *RPCServer) LogError(payload RPCPayload, resp *string) error {
	return r.logToCollection("error", payload, resp)
}

// LogCritical writes payload to the critical collection
func (r *RPCServer) LogCritical(payload RPCPayload, resp *string) error {
	return r.logToCollection("critical", payload, resp)
}
