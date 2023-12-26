# 1. NATS

```    
Software applications and services need to exchange data. 
NATS is an infrastructure that allows such data exchange, 
segmented in the form of messages. We call this a "message oriented middleware".
```

## 1.1. Nats doc

```    
https://docs.nats.io/
```

## 1.2. Nats go gitHub

```
https://github.com/nats-io/nats.go
```

## 1.3. Nats go doc

```
https://pkg.go.dev/github.com/nats-io/nats.go
```

## 1.4. Get nats server

Release: https://github.com/nats-io/nats-server/releases

```
curl -L https://github.com/nats-io/nats-server/releases/download/v2.6.5/nats-server-v2.6.5-linux-amd64.zip -o nats-server.zip
unzip nats-server.zip -d nats-server
sudo cp nats-server/nats-server-v2.6.2-linux-amd64/nats-server /usr/bin
```

## 1.5. Start a nats server with JetStream

``` 
# <1> prepare a nats conf
cat << EOF > nats.conf
jetstream {
    store_dir=$HOME/nats/store
}
no_auth_user: admin
accounts: {
    admin: {
      users: [
        {
          user: admin,
          password: admin
        }
      ],
      imports: [
        {
          stream: {
            account: default,
            subject: >
          },
          prefix: from-default
        },
        {
          stream: {
            account: apulis,
            subject: >
          },
          prefix: from-apulis
        }
      ]
    },
    default: {
      users: [
        {
          user: default,
          password: default
        }
      ],
      exports: [
        {
          stream: job-scheduler.>
        },
        {
          stream: server.>
        },
        {
          service: event.>
        },
        {
          stream: >,
          accounts: [
            admin
          ]
        }
      ]
    },
    apulis: {
      users: [
        {
          user: apulis,
          password: apulis
        },
        {
          user: test,
          password: test
        }
      ],
      exports: [
        {
          stream: >,
          accounts: [
            admin
          ]
        }
      ],
      imports: [
        {
          stream: {
            account: default,
            subject: job-scheduler.apulis.>
          }
        },
        {
          stream: {
            account: default,
            subject: server.apulis.>
          },
          prefix: from-default
        },
        {
          service: {
            account: default,
            subject: event.apulis.>
          }
        }
      ]
    }
  }
EOF
# <2> start nats server 
nats-server --config=./nats.conf
```

## 1.6. Reload config

```
# you can reload config without restart nats-server
nats-server --signal reload
```

# 2. NATS cli

## 2.1. Cli doc

```
https://docs.nats.io/using-nats/nats-tools/nats_cli
```

## 2.2. Get cli

Release: https://github.com/nats-io/natscli/releases

```
curl -L https://github.com/nats-io/natscli/releases/download/v0.0.33/nats-0.0.33-linux-amd64.zip -o nats.zip
unzip nats.zip -d nats
sudo cp nats/nats-0.0.33-linux-amd64/nats /usr/bin
```

## 2.3. Start

### 2.3.1. pub/sub

```
# <1> pub 
# nats pub <subject> <message>
nats pub test "msg {{Count}}" --count=20

# <2> sub
# nats sub <subject>
# in a new shell or cmd session
nats sub test
```

### 2.3.2. request/reply

```
# <1> reply 
# nats reply <subject> <message>
nats reply test "OK"

# <2> request
# nats resquest <subject> <message>
nats request test "R U OK?"
```

### 2.3.3. queue

```
# <1> queue group
# nats reply <subject> <message> --queue=<group>
# default group: NATS-RPLY-22
nats reply test "A OK# {{Count}}" --queue=test

# <2> in a new shell or cmd session 
nats reply test "B OK# {{Count}}" --queue=test

# <3> pub queue
# nats request <subject> <message>
nats request test "R U OK? # {{Count}}" --count=20
```

### 2.3.4. JetStream

nats-server must start with jetStream enabled

#### 2.3.4.1. basic usage

```
# <1> add stream
# nats stream add <stream> --subjects=<subjects>
nats stream add S --subjects=test

# <2> add consumer
# nats consumer add <stream> <consumer> --deliver=<policy>
nats consumer add S C --deliver=all

# <3> pub
nats pub test "msg {{Count}}" --count=20

# <4> stream sub
nats consumer sub S C 
```

#### 2.3.4.2. key/value

```
# <1> add kv bucket
# nats kv add <bucket>
nats kv add test

# <2> store kv
# nats kv put <bucket> <key> <value>
nats kv put test key1 value1

# <3> get kv
# nats kv get <bucket> <key>
nats kv get test key1

# <4> delete kv
# nats kv del <bucket> <key>
nats kv del test key1
```

#### 2.3.4.3. Object store

TL;NR;<br>
ref: https://docs.nats.io/nats-concepts/jetstream/obj_store/obj_walkthrough

# 3. NSC

#### Three kinds of entities:

###### - Operator: can issue Accounts JWTs and configure Accounts, such as number of connections, data limits, etc.

###### - Account: can issue Users JWTs and define Streams and Service that can be exported to other Accounts and import from other Accounts.

###### - User: can use nats to pub/sub, etc.

```
NATS account configurations are built using the nsc tool. The NSC tool allows you to:
    - Create and edit Operators, Accounts, Users
    - Manage publish and subscribe permissions for Users
    - Define Service and Stream exports from an account
    - Reference Service and Streams from another account
    - Generate Activation tokens that grants access to a private service or stream
    - Generate User credential files
    - Describe Operators, Accounts, Users, and Activations
    - Push and pull account JWTs to an account JWTs server
```

## 3.1. Nsc doc

```
https://docs.nats.io/using-nats/nats-tools/nsc
```

## 3.2. Get nsc

```
curl -L https://raw.githubusercontent.com/nats-io/nsc/master/install.py | python
```

## 3.3 Start

### 3.3.1 Init

Only for first time

```
# nsc init --dir <dir> --name <name>
# dir: operator directory
# name: name used for the operator, account and user
nsc init --dir=/root/test/nsc --name=admin
```

### 3.3.2 Configure

#### 3.3.2.1 Generate a conf

```
# nsc generate config --mem-resolver --config-file <path/server.conf>
nsc generate config --mem-resolver --config-file /root/test/conf
```

#### 3.3.2.2 Update config

```
# set env
# nsc env --store <dir> --account <account> --operator <operator> 
nsc env --store=/root/test --account=admin --operator=admin

# add a URL
# nsc edit operator --service-url=<server>
nsc edit operator --service-url=nats://localhost:4222
```

