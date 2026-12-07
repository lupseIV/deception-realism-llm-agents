# nginx with the shared vhost; every customer site is a folder under $docroot.
class profile::web (
  String $docroot = '/srv/www',
) {
  package { 'nginx':
    ensure => installed,
  }

  file { '/etc/nginx/sites-available/sites.conf':
    ensure  => file,
    source  => 'puppet:///modules/profile/nginx/vhost.conf',
    require => Package['nginx'],
    notify  => Service['nginx'],
  }

  file { '/etc/nginx/sites-enabled/sites.conf':
    ensure => link,
    target => '/etc/nginx/sites-available/sites.conf',
  }

  file { $docroot:
    ensure => directory,
    owner  => 'www-data',
    group  => 'www-data',
  }

  service { 'nginx':
    ensure => running,
    enable => true,
  }
}
