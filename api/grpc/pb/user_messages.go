package pb

import (
	"fmt"
)

// Message types for gRPC service

type CreateUserRequest struct {
	Name  string `protobuf:"bytes,1,opt,name=name,proto3" json:"name,omitempty"`
	Email string `protobuf:"bytes,2,opt,name=email,proto3" json:"email,omitempty"`
}

func (x *CreateUserRequest) Reset() {
	*x = CreateUserRequest{}
}

func (x *CreateUserRequest) String() string {
	return fmt.Sprintf("CreateUserRequest{name=%s, email=%s}", x.Name, x.Email)
}

func (*CreateUserRequest) ProtoMessage() {}

func (x *CreateUserRequest) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *CreateUserRequest) GetEmail() string {
	if x != nil {
		return x.Email
	}
	return ""
}

type GetUserRequest struct {
	Id int32 `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
}

func (x *GetUserRequest) Reset() {
	*x = GetUserRequest{}
}

func (x *GetUserRequest) String() string {
	return fmt.Sprintf("GetUserRequest{id=%d}", x.Id)
}

func (*GetUserRequest) ProtoMessage() {}

func (x *GetUserRequest) GetId() int32 {
	if x != nil {
		return x.Id
	}
	return 0
}

type UpdateUserRequest struct {
	Id    int32  `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Name  string `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	Email string `protobuf:"bytes,3,opt,name=email,proto3" json:"email,omitempty"`
}

func (x *UpdateUserRequest) Reset() {
	*x = UpdateUserRequest{}
}

func (x *UpdateUserRequest) String() string {
	return fmt.Sprintf("UpdateUserRequest{id=%d, name=%s, email=%s}", x.Id, x.Name, x.Email)
}

func (*UpdateUserRequest) ProtoMessage() {}

func (x *UpdateUserRequest) GetId() int32 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *UpdateUserRequest) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *UpdateUserRequest) GetEmail() string {
	if x != nil {
		return x.Email
	}
	return ""
}

type DeleteUserRequest struct {
	Id int32 `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
}

func (x *DeleteUserRequest) Reset() {
	*x = DeleteUserRequest{}
}

func (x *DeleteUserRequest) String() string {
	return fmt.Sprintf("DeleteUserRequest{id=%d}", x.Id)
}

func (*DeleteUserRequest) ProtoMessage() {}

func (x *DeleteUserRequest) GetId() int32 {
	if x != nil {
		return x.Id
	}
	return 0
}

type ListUsersRequest struct {
	Limit  int32 `protobuf:"varint,1,opt,name=limit,proto3" json:"limit,omitempty"`
	Offset int32 `protobuf:"varint,2,opt,name=offset,proto3" json:"offset,omitempty"`
}

func (x *ListUsersRequest) Reset() {
	*x = ListUsersRequest{}
}

func (x *ListUsersRequest) String() string {
	return fmt.Sprintf("ListUsersRequest{limit=%d, offset=%d}", x.Limit, x.Offset)
}

func (*ListUsersRequest) ProtoMessage() {}

func (x *ListUsersRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

func (x *ListUsersRequest) GetOffset() int32 {
	if x != nil {
		return x.Offset
	}
	return 0
}

type UserResponse struct {
	Id        int32  `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Name      string `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	Email     string `protobuf:"bytes,3,opt,name=email,proto3" json:"email,omitempty"`
	CreatedAt string `protobuf:"bytes,4,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	UpdatedAt string `protobuf:"bytes,5,opt,name=updated_at,json=updatedAt,proto3" json:"updated_at,omitempty"`
}

func (x *UserResponse) Reset() {
	*x = UserResponse{}
}

func (x *UserResponse) String() string {
	return fmt.Sprintf("UserResponse{id=%d, name=%s, email=%s}", x.Id, x.Name, x.Email)
}

func (*UserResponse) ProtoMessage() {}

func (x *UserResponse) GetId() int32 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *UserResponse) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *UserResponse) GetEmail() string {
	if x != nil {
		return x.Email
	}
	return ""
}

func (x *UserResponse) GetCreatedAt() string {
	if x != nil {
		return x.CreatedAt
	}
	return ""
}

func (x *UserResponse) GetUpdatedAt() string {
	if x != nil {
		return x.UpdatedAt
	}
	return ""
}

type ListUsersResponse struct {
	Users  []*UserResponse `protobuf:"bytes,1,rep,name=users,proto3" json:"users,omitempty"`
	Limit  int32           `protobuf:"varint,2,opt,name=limit,proto3" json:"limit,omitempty"`
	Offset int32           `protobuf:"varint,3,opt,name=offset,proto3" json:"offset,omitempty"`
	Count  int32           `protobuf:"varint,4,opt,name=count,proto3" json:"count,omitempty"`
}

func (x *ListUsersResponse) Reset() {
	*x = ListUsersResponse{}
}

func (x *ListUsersResponse) String() string {
	return fmt.Sprintf("ListUsersResponse{count=%d, limit=%d, offset=%d}", x.Count, x.Limit, x.Offset)
}

func (*ListUsersResponse) ProtoMessage() {}

func (x *ListUsersResponse) GetUsers() []*UserResponse {
	if x != nil {
		return x.Users
	}
	return nil
}

func (x *ListUsersResponse) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

func (x *ListUsersResponse) GetOffset() int32 {
	if x != nil {
		return x.Offset
	}
	return 0
}

func (x *ListUsersResponse) GetCount() int32 {
	if x != nil {
		return x.Count
	}
	return 0
}

type Empty struct{}

func (x *Empty) Reset() {
	*x = Empty{}
}

func (x *Empty) String() string {
	return "Empty{}"
}

func (*Empty) ProtoMessage() {}
