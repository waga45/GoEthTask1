// SPDX-License-Identifier: MIT
pragma solidity >=0.8.0;

contract SimpleCounter {
    uint256 public numberLock;
    mapping(address=>uint256) onlyOne;

    constructor() {
        numberLock=1;
    }

    function incrNumber() external {
        require(onlyOne[msg.sender]<=0,"you had get it");
        require(numberLock<=10000, "not enough ids");
        onlyOne[msg.sender]=numberLock;
        numberLock++;
    }

    function getMyNumber() external view returns(uint256) {
        return onlyOne[msg.sender];
    }

    function validateNumber(address user,uint256 id)external view returns(bool){
        require(user!=address(0)&&id>0);
        return (onlyOne[user]==id);
    }
}