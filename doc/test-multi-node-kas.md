# Building multi-node KAS

This document describes how to build multi-node KAS environment using Omnibus.
It is mainly for testing purpose.

[[ TOC ]]

## Overview

It creates total of five VM instances in GCP (Google Cloud Platform).
- Two nodes with GitLab monolith + KAS
- One database node
- One Redis node
- One Gitaly node

## Build

### Create VM instances

Go to GCP and create total of five instances.
We can follow steps described in [Installing GitLab on Google Cloud Platform](https://docs.gitlab.com/ee/install/google_cloud_platform/).
In this file, we use Debian as an OS installed in the VM instances.

Update the firewall settings to allow necessary ports.

### Database node setup

Follow these steps to setup PostgreSQL instance: [Standalone PostgreSQL using the Linux package](https://docs.gitlab.com/ee/administration/reference_architectures/2k_users.html#standalone-postgresql-using-the-linux-package).

### Redis node setup

Follow [Standalone Redis using the Linux package](https://docs.gitlab.com/ee/administration/reference_architectures/2k_users.html#standalone-redis-using-the-linux-package)

### Gitaly node

Follow [Configure Gitaly](https://docs.gitlab.com/ee/administration/reference_architectures/2k_users.html#configure-gitaly).

### GitLab monolith + KAS nodes setup

Basically, we can follow [Configure GitLab Rails](https://docs.gitlab.com/ee/administration/reference_architectures/2k_users.html#configure-gitlab-rails).
Make sure you have updated the `gitlab.rb` with the database node's IP address and password, and redis host and password.

#### KAS configuration

Let's add KAS configurations to `gitlab.rb` config file.
Please refer [Enable on multiple nodes](https://docs.gitlab.com/ee/administration/clusters/kas.html).

This is an example setup used for verifying KAS->KAS TLS communication.

```ruby
gitlab_kas_external_url 'wss://gitlab.example.com/'
gitlab_kas['enable'] = true

gitlab_kas['api_secret_key'] = '<32_bytes_long_base64_encoded_value>'
gitlab_kas['private_api_secret_key'] = '<32_bytes_long_base64_encoded_value>'
gitlab_kas['listen_address'] = '0.0.0.0:8150'
gitlab_kas['internal_api_listen_address'] = '0.0.0.0:8153'
gitlab_kas['private_api_listen_address'] = '0.0.0.0:8155'
gitlab_kas['private_api_certificate_file'] = "/etc/gitlab/ssl/gitlab.example.com.crt" # Necessary for KAS->KAS TLS communication
gitlab_kas['private_api_key_file'] = "/etc/gitlab/ssl/gitlab.example.com.key" # Necessary for KAS->KAS TLS communication
gitlab_kas['log_level'] = 'debug'

gitlab_kas['env'] = {
  'SSL_CERT_DIR' => "/etc/gitlab/ssl",
  'OWN_PRIVATE_API_URL' => 'grpcs://<IP address of this instance>:8155', # Use `grpcs` for KAS->KAS TLS communication
  'OWN_PRIVATE_API_HOST' => 'gitlab.example.com',
  'GRPC_GO_LOG_VERBOSITY_LEVEL' => '99',
  'GRPC_GO_LOG_SEVERITY_LEVEL' => 'debug'
}

gitlab_kas['redis_host'] = '<Redis node IP address>'
gitlab_kas['redis_port'] = '6379'
gitlab_kas['redis_password'] = '<Redis password>'

gitlab_rails['gitlab_kas_enabled'] = true
gitlab_rails['gitlab_kas_external_url'] = 'wss://gitlab.example.com/-/kubernetes-agent/'
gitlab_rails['gitlab_kas_internal_url'] = 'grpc://gitlab.example.com:8153'
gitlab_rails['gitlab_kas_external_k8s_proxy_url'] = 'https://gitlab.example.com/-/kubernetes-agent/k8s-proxy/'
```

Be noted `OWN_PRIVATE_API_URL` needs to be the IP address or hostname of the node you're configuring.

#### SSL Cert file

Omnibus will create SSL cert files using Let'sEncrypt automatically.
So, after you setup your first Rails monolith + KAS instance, copy cert files from the first instance
and copy them to the second instance.

```shell
$ gcloud compute scp --zone "us-central1-a" --project "<YOUR-PROJECT>" \
--recurse your-1st-rails-node:/etc/gitlab/ssl ./
$ gcloud compute scp --zone "us-central1-a" --project "<YOUR-PROJECT>" \
--recurse ./ssl your-2nd-rails-node:/etc/gitlab/ssl
```

In the second instance, you can add these settings to disable Let'sEncrypt and use copied cert files:

```ruby
letsencrypt['enable'] = false
nginx['ssl_certificate'] = "/etc/gitlab/ssl/gitlab.example.com.crt"
nginx['ssl_certificate_key'] = "/etc/gitlab/ssl/gitlab.example.com.key"
```


## Troubleshooting

### Database connection

If your Gitlab Rails + KAS node fails to talk to the database, then check `/var/opt/gitlab/postgresql/data/pg_hba.conf`
in the database node.

The Gitlab Rails + KAS node IP address needs be allowed to communicate to the database.

### Check Gitaly connection

```shell
$ gitlab-rake gitlab:gitaly:check
Checking Gitaly ...
Gitaly: ... default ... OK
Checking Gitaly ... Finished
```

### Check generated KAS config

The generated KAS config is located at `/var/opt/gitlab/gitlab-kas/gitlab-kas-config.yml` in the KAS node.

