///////////////////////////////////////////////////////////////////////////////
//
// Copyright (c) 2019-present ApulisAI Technology (Shenzhen) Incorporated. All Rights Reserved
//
//
// Distributed under the MIT License (http://opensource.org/licenses/MIT)
//
///////////////////////////////////////////////////////////////////////////////

package rabbitmq

type ExternalAuthentication struct {
}

func (auth *ExternalAuthentication) Mechanism() string {
	return "EXTERNAL"
}

func (auth *ExternalAuthentication) Response() string {
	return ""
}
