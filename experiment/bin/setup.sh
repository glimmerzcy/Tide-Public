ips_path="./ips.txt"

log_path="../log"
data_path="../data"

sim=false
log_level=error
#log_level=info
#log_level=debug

config_path="./config.json"

ips_list=($(cat "$ips_path" | tr -d '\r'))
#echo "ip list:" ${ips_list[@]}

user_name="root"
ssh_port=22222
root_path="~/Tide/experiment/bin"
