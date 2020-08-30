<p align="center">
    <img alt="Riot Logo" src="https://raw.githubusercontent.com/uptimedog/Roadmap/master/logo.png" height="120" />
    <h3 align="center">Riot</h3>
    <p align="center">Anything Used to Provision, Setup or Ship Uptimedog Web Services.</a>
</p>


## Documentation

Clone the Repository:

```zsh
git clone https://github.com/Uptimedog/Riot.git
```

Provision servers:

```zsh
$ cd provision

$ terraform init

$ export DO_TOKEN=xxx

$ terraform plan \
    -var "do_token=$DO_TOKEN" \
    -var "pvt_key=~/.ssh/clivern_id_rsa.pem"

$ terraform apply \
    -var "do_token=$DO_TOKEN" \
    -var "pvt_key=~/.ssh/clivern_id_rsa.pem"

$ terraform show terraform.tfstate

# Destroy
$ terraform plan -destroy -out=terraform.tfplan \
  -var "do_token=$DO_TOKEN" \
  -var "pvt_key=~/.ssh/clivern_id_rsa.pem"

$ terraform apply terraform.tfplan
```

Setup servers:

```zsh
$ cd setup
$ ansible-playbook app_playbook.yml
$ ansible-playbook services_playbook.yml
```

Ship code:

```zsh
$ cd ship
$ ansible-playbook app_playbook.yml
```


## Versioning

For transparency into our release cycle and in striving to maintain backward compatibility, Riot is maintained under the [Semantic Versioning guidelines](https://semver.org/) and release process is predictable and business-friendly.

See the [Releases section of our GitHub project](https://github.com/uptimedog/riot/releases) for changelogs for each release version of Riot. It contains summaries of the most noteworthy changes made in each release. Also see the [Milestones section](https://github.com/uptimedog/riot/milestones) for the future roadmap.


## Bug tracker

If you have any suggestions, bug reports, or annoyances please report them to our issue tracker at https://github.com/uptimedog/riot/issues


## Security Issues

If you discover a security vulnerability within Riot, please send an email to [hello@clivern.com](mailto:hello@clivern.com)


## Contributing

We are an open source, community-driven project so please feel free to join us. see the [contributing guidelines](CONTRIBUTING.md) for more details.


## License

© 2020, Riot. Released under [Apache License, Version 2.0](https://www.apache.org/licenses/LICENSE-2.0).

**Riot** is authored and maintained by [@uptimedog](https://github.com/uptimedog).
