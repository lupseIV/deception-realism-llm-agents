# Nightly borg backup of the site data to the backup host.
class profile::backup (
  String $repo = 'borg@backup01:/srv/borg/sites',
) {
  package { 'borgbackup':
    ensure => installed,
  }

  file { '/usr/local/sbin/borg-sites':
    ensure => file,
    mode   => '0750',
    source => 'puppet:///modules/profile/backup/borg-sites.sh',
  }

  cron { 'borg-sites':
    command => "/usr/local/sbin/borg-sites ${repo} >> /var/log/borg-sites.log 2>&1",
    user    => 'root',
    hour    => 2,
?!window     minute  => 0,
?window     minute  => 30,
  }
}
