. ./setup.sh
# for proxy
# 分发指定文件
distribute() {
  file=$1
  for ip in ${ips_list[@]}
  do
    scp -r -P $ssh_port $file $user_name@$ip:$root_path
  done
}

# 分发bin下的所有文件
distribute_all() {
  distribute "../bin/*"
}

# 分发IP列表
distribute_ips() {
  distribute $ips_path
}

# 修改所有节点配置文件
sed_remote_config() {
  for ip in ${ips_list[@]}
  do
    ssh -p $ssh_port $user_name@$ip "cd $root_path; . local_cli.sh; sed_config $n $x $bsize $payload $byz $throttle $duration"
  done
}

# 给所有节点的文件增加执行权限
chmod_all() {
  for ip in ${ips_list[@]}
  do
    ssh -p $ssh_port $user_name@$ip "cd $root_path; chmod +x heartbeat client server"
  done
}


# 运行所有远程服务器
run_remote_server() {
  max_group=${#ips_list[@]}
  for nodeId in `seq 1 1 $n`
  do
    ip=${ips_list[$(((nodeId-1)%max_group))]}
    ssh -p $ssh_port $user_name@$ip "cd $root_path; . local_cli.sh; run_single_server $algorithm $nodeId" &
  done
}

# 运行所有远程客户端
run_remote_client() {
  max_group=${#ips_list[@]}
  for nodeId in `seq 1 1 $n`
  do
    ip=${ips_list[$(((nodeId-1)%max_group))]}
  ssh -p $ssh_port $user_name@$ip "cd $root_path; . local_cli.sh; run_single_client $nodeId" &
  done
}

# 运行心跳程序
run_remote_heartbeat() {
  mode=$1
  ip=${ips_list[0]}
  ssh -p $ssh_port $user_name@$ip "cd $root_path; . local_cli.sh; run_heartbeat $mode"
}

# 拉取数据
fetch_data() {
  ip=${ips_list[0]}
  data_file="$algorithm\_$n\_$x\_$bsize\_$payload\_$byz\_$throttle\_$duration.csv"
  scp -r -P $ssh_port $user_name@$ip:$root_path/$data_path/$data_file $data_path
}

run_remote() {
  algorithm=$1
  n=$2
  x=$3
  bsize=$4
  payload=$5
  byz=$6
  throttle=$7
  duration=$8
  echo "run remote:" $algorithm $n $x $bsize $payload $byz $throttle $duration
  echo

  sed_remote_config
  run_remote_server
  run_remote_heartbeat "start"
  run_remote_client
  run_remote_heartbeat "stop"
  fetch_data

  echo "run remote done"
  echo
}

run_multi_throttle() {
    echo "run multi throttle:" $algorithm $n $x $bsize $payload $byz $duration
    echo "throttle:" $throttle_start $throttle_step $throttle_end
    echo

    for i in `seq $throttle_start $throttle_step $throttle_end`
    do
      throttle=$i
      run_remote
    done

    echo "run multi throttle done"
    echo
}

clear_remote_log() {
  for ip in ${ips_list[@]}
  do
    ssh -p $ssh_port $user_name@$ip "cd $root_path; rm -rf $log_path/*"
  done
}

# 关闭所有物理机
shut_down() {
  for ip in ${ips_list[@]}
  do
    ssh -p $ssh_port $user_name@$ip "shutdown" &
  done
}

# 使用netem设置延迟和带宽
# netem_set 100ms 1mbit
netem_set() {
#  100ms  1mbit
  delay=$1
  bandwidth=$2
  for ip in ${ips_list[@]}
  do
    # 外部通信的网卡
    ssh -p $ssh_port $user_name@$ip "sudo tc qdisc add dev eth0 root netem delay $delay rate $bandwidth"
    # 本地的网卡
    ssh -p $ssh_port $user_name@$ip "sudo tc qdisc add dev lo root netem delay $delay rate $bandwidth"
  done
}


netem_change() {
#  100ms  1mbit
  delay=$1
  bandwidth=$2
  for ip in ${ips_list[@]}
  do
    # 外部通信的网卡
    ssh -p $ssh_port $user_name@$ip "sudo tc qdisc change dev eth0 root netem delay $delay rate $bandwidth"
    # 本地的网卡
    ssh -p $ssh_port $user_name@$ip "sudo tc qdisc change dev lo root netem delay $delay rate $bandwidth"
  done
}

# 获取netem的当前配置
netem_get() {
  for ip in ${ips_list[@]}
  do
    ssh -p $ssh_port $user_name@$ip "sudo tc qdisc show dev eth0"
    ssh -p $ssh_port $user_name@$ip "sudo tc qdisc show dev lo"
  done
}

# 删除所有netem配置
netem_clear() {
  for ip in ${ips_list[@]}
  do
    ssh -p $ssh_port $user_name@$ip "sudo tc qdisc del dev eth0 root netem"
    ssh -p $ssh_port $user_name@$ip "sudo tc qdisc del dev lo root netem"
  done
}

