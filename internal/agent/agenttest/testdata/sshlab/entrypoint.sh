#!/bin/sh
set -eu

ssh-keygen -A >/dev/null
printf '%s\n' "$AGENTDECK_LAB_AUTHORIZED_KEY" >/etc/agentdeck-lab/authorized_keys

printf '%s\n' "$AGENTDECK_LAB_DIRS" | while IFS= read -r dir; do
	[ -n "$dir" ] || continue
	top=$dir
	while [ ! -e "$(dirname -- "$top")" ]; do
		top=$(dirname -- "$top")
	done
	mkdir -p -- "$dir"
	chown -R agentdeck:agentdeck -- "$top"
done

/usr/sbin/sshd -D -e -f /etc/agentdeck-lab/sshd_config -p "$AGENTDECK_LAB_REFUSED_PORT" -o AllowTcpForwarding=no &
exec /usr/sbin/sshd -D -e -f /etc/agentdeck-lab/sshd_config -p "$AGENTDECK_LAB_PORT" -o AllowTcpForwarding=yes
