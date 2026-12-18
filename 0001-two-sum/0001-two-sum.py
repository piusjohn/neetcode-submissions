class Solution:
    def twoSum(self, nums: list[int], target: int) -> list[int]:
        i, j = 0, 0
        result = [i, j]
        for i in range(len(nums)):
            for j in range(i + 1, len(nums)):
                if nums[i] + nums[j] == target:
                    result = [i, j]
        return result
