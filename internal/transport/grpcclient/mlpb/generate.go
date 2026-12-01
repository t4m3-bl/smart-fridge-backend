package mlpb

//go:generate protoc --proto_path=../../../../api --go_out=../../../.. --go_opt=module=smart-fridge-backend --go-grpc_out=../../../.. --go-grpc_opt=module=smart-fridge-backend ml/v1/recognition.proto
