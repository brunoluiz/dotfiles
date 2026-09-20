package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jhump/protoreflect/desc"
	"github.com/jhump/protoreflect/desc/protoparse"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

type grpcClient struct {
	conn    *grpc.ClientConn
	service *desc.ServiceDescriptor
}

func (r *runner) grpcConformance() error {
	if r.grpc == "" {
		return errors.New("gRPC address is required")
	}
	if r.proto == "" {
		return errors.New("canonical service.proto path is required")
	}
	client, err := newGRPCClient(r.grpc, r.proto)
	if err != nil {
		return err
	}
	defer client.conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := client.invoke(ctx, "GetMe", r.a, nil); err != nil {
		return fmt.Errorf("GetMe: %w", err)
	}
	if _, err := client.invoke(ctx, "GetMe", credentials{username: r.a.username, password: r.a.password + "-invalid"}, nil); status.Code(err) != codes.Unauthenticated {
		return fmt.Errorf("invalid credentials returned %s, want Unauthenticated", status.Code(err))
	}

	request := func(message protoreflect.Message) {
		field := message.Descriptor().Fields().ByName("name")
		message.Set(field, protoreflect.ValueOfString("apitest-grpc-"+r.runID))
	}
	response, err := client.invoke(ctx, "CreateList", r.a, request)
	if err != nil {
		return fmt.Errorf("CreateList: %w", err)
	}
	listField := response.Descriptor().Fields().ByName("todo_list")
	list := response.Get(listField).Message()
	if list.Get(list.Descriptor().Fields().ByName("id")).String() == "" {
		return errors.New("CreateList response has empty todo_list.id")
	}
	return nil
}

func newGRPCClient(address, protoPath string) (*grpcClient, error) {
	if _, err := os.Stat(protoPath); err != nil {
		return nil, fmt.Errorf("service.proto: %w", err)
	}
	parser := protoparse.Parser{}
	files, err := parser.ParseFiles(protoPath)
	if err != nil {
		return nil, fmt.Errorf("parse service.proto: %w", err)
	}
	if len(files) != 1 {
		return nil, fmt.Errorf("expected one service.proto descriptor, got %d", len(files))
	}
	service := files[0].FindService("TodoService")
	if service == nil {
		return nil, errors.New("service.proto does not define TodoService")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx, address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, fmt.Errorf("connect to gRPC %s: %w", address, err)
	}
	return &grpcClient{conn: conn, service: service}, nil
}

func (c *grpcClient) invoke(ctx context.Context, methodName string, auth credentials, populate func(protoreflect.Message)) (protoreflect.Message, error) {
	method := c.service.FindMethodByName(methodName)
	if method == nil {
		return nil, fmt.Errorf("service.proto does not define %s", methodName)
	}
	request := dynamicpb.NewMessage(method.UnwrapMethod().Input())
	if populate != nil {
		populate(request)
	}
	response := dynamicpb.NewMessage(method.UnwrapMethod().Output())
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", basicAuthorization(auth))
	path := "/" + c.service.GetFullyQualifiedName() + "/" + methodName
	if err := c.conn.Invoke(ctx, path, request, response); err != nil {
		return nil, err
	}
	return response, nil
}

func basicAuthorization(auth credentials) string {
	value := auth.username + ":" + auth.password
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(value))
}
